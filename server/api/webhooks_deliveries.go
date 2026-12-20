package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/audit"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/webhooks"
)

func (s *AppState) handleListWebhookDeliveries(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if _, err := admin(r); err != nil {
		return err
	}
	id, err := webhookPathID(r, "id", errNoWebhook)
	if err != nil {
		return err
	}
	page, err := httpapi.ReadPage(r, webhookPageDefault, webhookPageMax)
	if err != nil {
		return err
	}
	db := s.Core.Store.Read()
	if _, err := webhookLoad(ctx, db, id); err != nil {
		return err
	}
	where, args := webhookKeyset(page, []any{id})
	rows, err := db.Query(ctx,
		"SELECT "+webhookDeliveryColumns+" FROM webhook_deliveries WHERE webhook_id = $1 "+webhookAndWhere(where), args...)
	if err != nil {
		return err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.WebhookDelivery, error) {
		return webhookScanDelivery(row)
	})
	if err != nil {
		return err
	}
	out := model.WebhookDeliveryList{}
	out.Deliveries, out.NextCursor = webhookPage(list, page.Limit, func(d model.WebhookDelivery) httpapi.Cursor {
		return httpapi.Cursor{CreatedAt: d.CreatedAt, ID: d.ID}
	})
	if page.IncludeTotal {
		var total int
		err := db.QueryRow(ctx, "SELECT count(*) FROM webhook_deliveries WHERE webhook_id = $1", id).Scan(&total)
		if err != nil {
			return err
		}
		out.Total = &total
	}
	return httpapi.WriteJSON(w, http.StatusOK, out)
}

func (s *AppState) webhookWithSecret(ctx context.Context, id uuid.UUID) (model.Webhook, string, error) {
	var sealed []byte
	hook, err := webhookLoad(ctx, s.Core.Store.Read(), id)
	if err != nil {
		return hook, "", err
	}
	err = s.Core.Store.Read().QueryRow(ctx, "SELECT secret_sealed FROM webhooks WHERE id = $1", id).Scan(&sealed)
	if errors.Is(err, pgx.ErrNoRows) {
		return hook, "", errNoWebhook
	}
	if err != nil {
		return hook, "", err
	}
	secret, err := s.Webhooks.OpenSecret(id, sealed)
	if err != nil {
		return hook, "", errWebhookSecret
	}
	return hook, secret, nil
}

func (s *AppState) handleTestWebhook(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if _, err := admin(r); err != nil {
		return err
	}
	id, err := webhookPathID(r, "id", errNoWebhook)
	if err != nil {
		return err
	}
	hook, secret, err := s.webhookWithSecret(ctx, id)
	if err != nil {
		return err
	}
	result := s.Webhooks.Test(ctx, hook.URL, secret)
	err = audit.RecordAlone(ctx, s.Core.Store, audit.ActorFrom(r), "webhook.test", "webhook", id.String(),
		map[string]any{"url": hook.URL, "status": string(result.Status)})
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, result)
}

func (s *AppState) handleReplayWebhookDelivery(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if _, err := admin(r); err != nil {
		return err
	}
	id, err := webhookPathID(r, "id", errNoWebhook)
	if err != nil {
		return err
	}
	deliveryID, err := webhookPathID(r, "delivery_id", errNoWebhookDelivery)
	if err != nil {
		return err
	}
	hook, secret, err := s.webhookWithSecret(ctx, id)
	if err != nil {
		return err
	}
	delivery, err := webhookScanDelivery(s.Core.Store.Read().QueryRow(ctx,
		"SELECT "+webhookDeliveryColumns+" FROM webhook_deliveries WHERE id = $1 AND webhook_id = $2", deliveryID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return errNoWebhookDelivery
	}
	if err != nil {
		return err
	}
	if !webhooks.Valid(delivery.Event) {
		return errWebhookStaleEvent
	}
	result := s.Webhooks.Replay(ctx, hook.URL, secret, delivery.Event, delivery.ID, delivery.Payload)
	err = audit.RecordAlone(ctx, s.Core.Store, audit.ActorFrom(r), "webhook.replay", "webhook", id.String(),
		map[string]any{"delivery_id": deliveryID.String(), "event": delivery.Event, "status": string(result.Status)})
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, result)
}

func webhookKeyset(page httpapi.Page, args []any) (string, []any) {
	var where string
	if page.Cursor != nil {
		args = append(args, page.Cursor.CreatedAt, page.Cursor.ID)
		where = fmt.Sprintf("WHERE (created_at, id) < ($%d, $%d) ", len(args)-1, len(args))
	}
	args = append(args, page.Limit+1)
	clause := where + fmt.Sprintf("ORDER BY created_at DESC, id DESC LIMIT $%d", len(args))
	if page.Cursor == nil && page.Offset > 0 {
		args = append(args, page.Offset)
		clause += fmt.Sprintf(" OFFSET $%d", len(args))
	}
	return clause, args
}

func webhookAndWhere(clause string) string {
	if rest, ok := strings.CutPrefix(clause, "WHERE "); ok {
		return "AND " + rest
	}
	return clause
}

func webhookPage[T any](items []T, limit int, cursor func(T) httpapi.Cursor) ([]T, *string) {
	if items == nil {
		items = []T{}
	}
	if len(items) <= limit {
		return items, nil
	}
	items = items[:limit]
	next := httpapi.EncodeCursor(cursor(items[len(items)-1]))
	return items, &next
}
