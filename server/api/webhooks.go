package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/audit"
	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/hub"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/settings"
	"github.com/bigint/rag.computer/server/store"
	"github.com/bigint/rag.computer/server/urlsafe"
	"github.com/bigint/rag.computer/server/webhooks"
)

const (
	webhookMaxURL        = 2048
	webhookMaxCollection = 120
	webhookPageDefault   = 50
	webhookPageMax       = 100
)

var (
	errNoWebhook         = httpapi.ErrNotFound("webhook")
	errNoWebhookDelivery = httpapi.ErrNotFound("delivery")
	errWebhookStaleEvent = httpapi.ErrMessage(http.StatusBadRequest, "That delivery's event is no longer supported.")
	errWebhookSecret     = httpapi.ErrMessage(http.StatusInternalServerError,
		"This webhook's secret can't be opened with the current secrets key.")
)

const webhookColumns = "id, url, events, collections, active, created_by, created_at, updated_at"

const webhookDeliveryColumns = `id, webhook_id, event, payload, status, attempts, last_status_code, last_error,
created_at, completed_at`

func (s *AppState) webhooksRoutes() httpapi.Routes {
	return httpapi.Routes{
		{Pattern: "POST /v1/admin/webhooks", Handler: s.handleCreateWebhook},
		{Pattern: "GET /v1/admin/webhooks", Handler: s.handleListWebhooks},
		{Pattern: "GET /v1/admin/webhooks/{id}", Handler: s.handleGetWebhook},
		{Pattern: "PUT /v1/admin/webhooks/{id}", Handler: s.handleUpdateWebhook},
		{Pattern: "DELETE /v1/admin/webhooks/{id}", Handler: s.handleDeleteWebhook},
		{Pattern: "GET /v1/admin/webhooks/{id}/deliveries", Handler: s.handleListWebhookDeliveries},
		{Pattern: "POST /v1/admin/webhooks/{id}/test", Handler: s.handleTestWebhook},
		{Pattern: "POST /v1/admin/webhooks/{id}/deliveries/{delivery_id}/replay", Handler: s.handleReplayWebhookDelivery},
	}
}

func webhookScan(row pgx.Row) (model.Webhook, error) {
	var w model.Webhook
	var collections []string
	err := row.Scan(&w.ID, &w.URL, &w.Events, &collections, &w.Active, &w.CreatedBy, &w.CreatedAt, &w.UpdatedAt)
	w.Events = webhooks.Supported(w.Events)
	if len(collections) > 0 {
		w.Collections = &collections
	}
	return w, err
}

func webhookScanDelivery(row pgx.Row) (model.WebhookDelivery, error) {
	var d model.WebhookDelivery
	err := row.Scan(&d.ID, &d.WebhookID, &d.Event, &d.Payload, &d.Status, &d.Attempts, &d.LastStatusCode,
		&d.LastError, &d.CreatedAt, &d.CompletedAt)
	if d.Payload == nil {
		d.Payload = map[string]any{}
	}
	return d, err
}

func webhookPathID(r *http.Request, name string, missing error) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue(name))
	if err != nil {
		return uuid.UUID{}, missing
	}
	return id, nil
}

func webhookLoad(ctx context.Context, db store.DB, id uuid.UUID) (model.Webhook, error) {
	w, err := webhookScan(db.QueryRow(ctx, "SELECT "+webhookColumns+" FROM webhooks WHERE id = $1", id))
	if errors.Is(err, pgx.ErrNoRows) {
		return w, errNoWebhook
	}
	return w, err
}

func webhookURLProblem(raw string, allowLocal bool) string {
	if strings.TrimSpace(raw) == "" {
		return "can't be blank"
	}
	if len(raw) > webhookMaxURL {
		return fmt.Sprintf("is too long (maximum is %d characters)", webhookMaxURL)
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Hostname() == "" {
		return "must include a hostname"
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "https" && !(allowLocal && scheme == "http") {
		return "must use HTTPS"
	}
	return ""
}

func webhookCheckEvents(invalid *form.FieldErrors, events []string) []string {
	if len(events) == 0 {
		invalid.Add("events", "must list at least one event")
		return nil
	}
	kept := make([]string, 0, len(events))
	for _, event := range events {
		if !webhooks.Valid(event) {
			invalid.Add("events", fmt.Sprintf("%q isn't a webhook event", event))
			continue
		}
		if !slices.Contains(kept, event) {
			kept = append(kept, event)
		}
	}
	return kept
}

func webhookCheckCollections(invalid *form.FieldErrors, collections []string) []string {
	kept := make([]string, 0, len(collections))
	for _, name := range collections {
		name = strings.TrimSpace(name)
		if name == "" || len(name) > webhookMaxCollection {
			invalid.Add("collections", "must be collection names")
			continue
		}
		if !slices.Contains(kept, name) {
			kept = append(kept, name)
		}
	}
	if len(kept) == 0 {
		return nil
	}
	return kept
}

func (s *AppState) webhookCheckTarget(raw string, allowLocal bool) error {
	if err := urlsafe.CheckBaseURL(raw, nil, allowLocal); err != nil {
		var unsafe *urlsafe.Error
		if errors.As(err, &unsafe) {
			return httpapi.ErrMessage(http.StatusBadRequest, unsafe.Message)
		}
		return httpapi.ErrMessage(http.StatusBadRequest, "Webhook URL rejected.")
	}
	return nil
}

func (s *AppState) handleCreateWebhook(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, err := admin(r)
	if err != nil {
		return err
	}
	input, err := httpapi.ReadJSON[model.WebhookInput](r)
	if err != nil {
		return err
	}
	allowLocal := s.Core.Settings.Bool(ctx, settings.AllowLocalWebhooks)
	var invalid form.FieldErrors
	if problem := webhookURLProblem(input.URL, allowLocal); problem != "" {
		invalid.Add("url", problem)
	}
	events := webhookCheckEvents(&invalid, input.Events)
	collections := webhookCheckCollections(&invalid, input.Collections)
	if err := invalid.Err(); err != nil {
		return err
	}
	limit := s.Core.Settings.Int(ctx, settings.WebhookMaxCount)
	var count int
	if err := s.Core.Store.Read().QueryRow(ctx, "SELECT count(*) FROM webhooks").Scan(&count); err != nil {
		return err
	}
	if count >= limit {
		return httpapi.ErrMessage(http.StatusBadRequest, fmt.Sprintf("You can have at most %d webhooks.", limit))
	}
	if err := s.webhookCheckTarget(input.URL, allowLocal); err != nil {
		return err
	}

	id := uuid.Must(uuid.NewV7())
	secret := webhooks.NewSecret()
	now := store.Now()
	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	created, err := webhookScan(tx.QueryRow(ctx,
		`INSERT INTO webhooks (id, url, secret_sealed, events, collections, active, created_by, created_at, updated_at)
         VALUES ($1, $2, $3, $4, $5, true, $6, $7, $7)
         RETURNING `+webhookColumns,
		id, input.URL, s.Webhooks.SealSecret(id, secret), events, collections, p.UserID, now))
	if err != nil {
		return err
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "webhook.create", "webhook", id.String(),
		map[string]any{"url": created.URL, "events": created.Events})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.Core.Live.Changed(hub.TopicWebhooks)
	return httpapi.WriteJSON(w, http.StatusCreated, model.CreatedWebhook{Webhook: created, Secret: secret})
}

func (s *AppState) handleListWebhooks(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if _, err := admin(r); err != nil {
		return err
	}
	page, err := httpapi.ReadPage(r, webhookPageDefault, webhookPageMax)
	if err != nil {
		return err
	}
	where, args := webhookKeyset(page, nil)
	rows, err := s.Core.Store.Read().Query(ctx,
		"SELECT "+webhookColumns+" FROM webhooks "+where, args...)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.Webhook, error) { return webhookScan(row) })
	if err != nil {
		return err
	}
	out := model.WebhookList{Webhooks: list}
	out.Webhooks, out.NextCursor = webhookPage(list, page.Limit, func(h model.Webhook) httpapi.Cursor {
		return httpapi.Cursor{CreatedAt: h.CreatedAt, ID: h.ID}
	})
	if page.IncludeTotal {
		var total int
		if err := s.Core.Store.Read().QueryRow(ctx, "SELECT count(*) FROM webhooks").Scan(&total); err != nil {
			return err
		}
		out.Total = &total
	}
	return httpapi.WriteJSON(w, http.StatusOK, out)
}

func (s *AppState) handleGetWebhook(w http.ResponseWriter, r *http.Request) error {
	if _, err := admin(r); err != nil {
		return err
	}
	id, err := webhookPathID(r, "id", errNoWebhook)
	if err != nil {
		return err
	}
	hook, err := webhookLoad(r.Context(), s.Core.Store.Read(), id)
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, hook)
}

func (s *AppState) handleUpdateWebhook(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if _, err := admin(r); err != nil {
		return err
	}
	id, err := webhookPathID(r, "id", errNoWebhook)
	if err != nil {
		return err
	}
	input, err := httpapi.ReadJSON[model.WebhookUpdate](r)
	if err != nil {
		return err
	}
	allowLocal := s.Core.Settings.Bool(ctx, settings.AllowLocalWebhooks)
	var invalid form.FieldErrors
	var fields []string
	if input.URL != nil {
		if problem := webhookURLProblem(*input.URL, allowLocal); problem != "" {
			invalid.Add("url", problem)
		}
		fields = append(fields, "url")
	}
	var events, collections []string
	if input.Events != nil {
		events = webhookCheckEvents(&invalid, *input.Events)
		fields = append(fields, "events")
	}
	if input.Collections != nil {
		collections = webhookCheckCollections(&invalid, *input.Collections)
		fields = append(fields, "collections")
	}
	if input.Active != nil {
		fields = append(fields, "active")
	}
	if err := invalid.Err(); err != nil {
		return err
	}
	if input.URL != nil {
		if err := s.webhookCheckTarget(*input.URL, allowLocal); err != nil {
			return err
		}
	}

	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	updated, err := webhookScan(tx.QueryRow(ctx,
		`UPDATE webhooks SET
             url = COALESCE($2, url),
             events = CASE WHEN $3 THEN $4 ELSE events END,
             collections = CASE WHEN $5 THEN $6 ELSE collections END,
             active = COALESCE($7, active),
             updated_at = $8
         WHERE id = $1
         RETURNING `+webhookColumns,
		id, input.URL, input.Events != nil, events, input.Collections != nil, collections, input.Active, store.Now()))
	if errors.Is(err, pgx.ErrNoRows) {
		return errNoWebhook
	}
	if err != nil {
		return err
	}
	if fields == nil {
		fields = []string{}
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "webhook.update", "webhook", id.String(),
		map[string]any{"url": updated.URL, "fields": fields})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.Core.Live.Changed(hub.TopicWebhooks)
	return httpapi.WriteJSON(w, http.StatusOK, updated)
}

func (s *AppState) handleDeleteWebhook(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if _, err := admin(r); err != nil {
		return err
	}
	id, err := webhookPathID(r, "id", errNoWebhook)
	if err != nil {
		return err
	}
	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	var deletedURL string
	err = tx.QueryRow(ctx, "DELETE FROM webhooks WHERE id = $1 RETURNING url", id).Scan(&deletedURL)
	if errors.Is(err, pgx.ErrNoRows) {
		return errNoWebhook
	}
	if err != nil {
		return err
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "webhook.delete", "webhook", id.String(),
		map[string]any{"url": deletedURL})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.Core.Live.Changed(hub.TopicWebhooks)
	return httpapi.WriteJSON(w, http.StatusOK, model.Status{Status: "ok", Message: "Webhook deleted."})
}
