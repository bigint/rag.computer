package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/bigint/rag.computer/server/audit"
	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/connectors"
	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/hub"
	"github.com/bigint/rag.computer/server/model"
)

const (
	connectorDefaultInterval = 24
	connectorMaxInterval     = 24 * 30
	connectorJobsDefault     = 20
	connectorJobsMax         = 100
)

var errNoConnectorProvider = httpapi.ErrNotFound("connector provider")

func (s *AppState) connectorsRoutes() httpapi.Routes {
	return httpapi.Routes{
		{Pattern: "GET /v1/connectors/{provider}/sources", Handler: s.handleListConnectorSources},
		{Pattern: "POST /v1/connectors/{provider}/sources", Handler: s.handleCreateConnectorSource},
		{Pattern: "PATCH /v1/connectors/{provider}/sources/{id}", Handler: s.handleUpdateConnectorSource},
		{Pattern: "DELETE /v1/connectors/{provider}/sources/{id}", Handler: s.handleDeleteConnectorSource},
		{Pattern: "POST /v1/connectors/{provider}/sources/{id}/sync", Handler: s.handleSyncConnectorSource},
		{Pattern: "GET /v1/connectors/{provider}/sync-jobs", Handler: s.handleListConnectorSyncJobs},
	}
}

func connectorProvider(r *http.Request) (connectors.Provider, error) {
	p, ok := connectors.Lookup(r.PathValue("provider"))
	if !ok {
		return p, errNoConnectorProvider
	}
	return p, nil
}

func connectorFailure(err error) error {
	var public *connectors.Error
	switch {
	case errors.Is(err, connectors.ErrNoSource):
		return httpapi.ErrMessage(http.StatusNotFound, err.Error())
	case errors.Is(err, connectors.ErrNoCollection), errors.Is(err, connectors.ErrAlreadySyncing),
		errors.Is(err, connectors.ErrCredentials), errors.Is(err, connectors.ErrBucket):
		return httpapi.ErrMessage(http.StatusBadRequest, err.Error())
	case errors.As(err, &public):
		return httpapi.ErrMessage(http.StatusBadRequest, public.Message)
	}
	return err
}

func (s *AppState) connectorLoadSource(ctx context.Context, r *http.Request, p connectors.Provider) (connectors.Source, error) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return connectors.Source{}, connectorFailure(connectors.ErrNoSource)
	}
	source, err := connectors.LoadSource(ctx, s.Core.Store.Read(), p, id)
	if err != nil {
		return connectors.Source{}, connectorFailure(err)
	}
	return source, nil
}

func connectorLength(invalid *form.FieldErrors, field, value string, low, high int) {
	n := utf8.RuneCountInString(value)
	switch {
	case n < low && low == 1:
		invalid.Add(field, "can't be blank")
	case n < low:
		invalid.Add(field, fmt.Sprintf("is too short (minimum is %d characters)", low))
	case n > high:
		invalid.Add(field, fmt.Sprintf("is too long (maximum is %d characters)", high))
	}
}

func connectorOptionalLength(invalid *form.FieldErrors, field string, value *string, low, high int) {
	if value != nil {
		connectorLength(invalid, field, *value, low, high)
	}
}

func connectorInterval(invalid *form.FieldErrors, hours *int) {
	if hours != nil && (*hours < 1 || *hours > connectorMaxInterval) {
		invalid.Add("sync_interval_hours", fmt.Sprintf("must be from 1 to %d", connectorMaxInterval))
	}
}

func (s *AppState) handleListConnectorSources(w http.ResponseWriter, r *http.Request) error {
	if _, err := admin(r); err != nil {
		return err
	}
	p, err := connectorProvider(r)
	if err != nil {
		return err
	}
	collection := r.URL.Query().Get("collection")
	if utf8.RuneCountInString(collection) > webhookMaxCollection {
		return form.Invalid("collection", "is too long (maximum is 120 characters)")
	}
	sources, err := connectors.ListSources(r.Context(), s.Core.Store.Read(), p, collection)
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, model.ConnectorSourceList{Sources: sources, Total: len(sources)})
}

func (s *AppState) handleCreateConnectorSource(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	principal, err := admin(r)
	if err != nil {
		return err
	}
	p, err := connectorProvider(r)
	if err != nil {
		return err
	}
	input, err := httpapi.ReadJSON[model.ConnectorSourceInput](r)
	if err != nil {
		return err
	}
	var invalid form.FieldErrors
	connectorLength(&invalid, "collection_name", input.CollectionName, 1, 120)
	connectorLength(&invalid, "bucket", strings.TrimSpace(input.Bucket), 1, 255)
	connectorLength(&invalid, "prefix", input.Prefix, 0, 1024)
	connectorOptionalLength(&invalid, "region", input.Region, 0, 100)
	connectorOptionalLength(&invalid, "endpoint_url", input.EndpointURL, 0, 500)
	connectorLength(&invalid, "access_key_id", strings.TrimSpace(input.AccessKeyID), 1, 500)
	connectorLength(&invalid, "secret_access_key", strings.TrimSpace(input.SecretAccessKey), 1, 5000)
	connectorOptionalLength(&invalid, "session_token", input.SessionToken, 0, 5000)
	connectorInterval(&invalid, input.SyncIntervalHours)
	if err := invalid.Err(); err != nil {
		return err
	}
	if _, err := catalog.ByName(ctx, s.Core.Store.Read(), input.CollectionName); err != nil {
		if errors.Is(err, catalog.ErrNotFound) {
			return connectorFailure(connectors.ErrNoCollection)
		}
		return err
	}
	endpoint := connectors.CleanOptional(input.EndpointURL)
	spec := connectors.SourceSpec{
		Config: connectors.S3Config{
			Bucket:         strings.TrimSpace(input.Bucket),
			Prefix:         connectors.CleanPrefix(input.Prefix),
			Region:         connectors.NormalizeRegion(connectorText(input.Region), endpoint),
			EndpointURL:    endpoint,
			ForcePathStyle: input.ForcePathStyle,
		},
		Credentials: connectors.Credentials{
			AccessKeyID:     strings.TrimSpace(input.AccessKeyID),
			SecretAccessKey: strings.TrimSpace(input.SecretAccessKey),
			SessionToken:    connectorText(connectors.CleanOptional(input.SessionToken)),
		},
		ScheduleEnabled:   input.ScheduleEnabled == nil || *input.ScheduleEnabled,
		SyncIntervalHours: connectorDefaultInterval,
		UserMetadata:      input.Metadata,
	}
	if input.SyncIntervalHours != nil {
		spec.SyncIntervalHours = *input.SyncIntervalHours
	}
	if spec.UserMetadata == nil {
		spec.UserMetadata = map[string]any{}
	}
	if err := connectors.Probe(ctx, spec.Config, spec.Credentials); err != nil {
		return connectorFailure(err)
	}

	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	source, job, err := s.Connectors.CreateSource(ctx, tx, p, input.CollectionName, spec, principal.UserID)
	if err != nil {
		return connectorFailure(err)
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "connector."+p.Slug+"_source.create", "connector_source",
		source.ID.String(), map[string]any{
			"collection":  source.CollectionName,
			"root_id":     source.RootID,
			"sync_job_id": job.ID.String(),
		})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.Core.Live.Changed(hub.TopicConnectors, hub.TopicCollection(source.CollectionID))
	return httpapi.WriteJSON(w, http.StatusCreated, source.Public())
}

func (s *AppState) handleListConnectorSyncJobs(w http.ResponseWriter, r *http.Request) error {
	if _, err := admin(r); err != nil {
		return err
	}
	p, err := connectorProvider(r)
	if err != nil {
		return err
	}
	query := r.URL.Query()
	var invalid form.FieldErrors
	collection := query.Get("collection")
	connectorLength(&invalid, "collection", collection, 0, 120)
	limit, ok := httpapi.QueryInt(query, "limit", connectorJobsDefault)
	if !ok || limit < 1 || limit > connectorJobsMax {
		invalid.Add("limit", fmt.Sprintf("must be a whole number from 1 to %d", connectorJobsMax))
	}
	if err := invalid.Err(); err != nil {
		return err
	}
	var sourceID *uuid.UUID
	if raw := query.Get("source_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return httpapi.ErrMessage(http.StatusBadRequest, "That source ID is invalid.")
		}
		sourceID = &id
	}
	jobs, total, err := connectors.ListJobs(r.Context(), s.Core.Store.Read(), p, collection, sourceID, limit)
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, model.ConnectorSyncJobList{Jobs: jobs, Total: total})
}

func connectorText(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
