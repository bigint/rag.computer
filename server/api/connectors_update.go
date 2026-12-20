package api

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"net/http"
	"strings"

	"github.com/bigint/rag.computer/server/audit"
	"github.com/bigint/rag.computer/server/connectors"
	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/hub"
	"github.com/bigint/rag.computer/server/model"
)

func connectorReadUpdate(r *http.Request) (model.ConnectorSourceUpdate, map[string]jsontext.Value, error) {
	var input model.ConnectorSourceUpdate
	body, err := httpapi.ReadBody(r, httpapi.MaxJSONBody)
	if err != nil {
		return input, nil, httpapi.ErrTooLarge
	}
	var keys map[string]jsontext.Value
	if json.Unmarshal(body, &keys) != nil || json.Unmarshal(body, &input) != nil {
		return input, nil, httpapi.ErrUnreadable
	}
	return input, keys, nil
}

func (s *AppState) handleUpdateConnectorSource(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if _, err := admin(r); err != nil {
		return err
	}
	p, err := connectorProvider(r)
	if err != nil {
		return err
	}
	input, keys, err := connectorReadUpdate(r)
	if err != nil {
		return err
	}
	var invalid form.FieldErrors
	if input.Bucket != nil {
		connectorLength(&invalid, "bucket", strings.TrimSpace(*input.Bucket), 1, 255)
	}
	connectorOptionalLength(&invalid, "prefix", input.Prefix, 0, 1024)
	connectorOptionalLength(&invalid, "region", input.Region, 0, 100)
	connectorOptionalLength(&invalid, "endpoint_url", input.EndpointURL, 0, 500)
	if input.AccessKeyID != nil {
		connectorLength(&invalid, "access_key_id", strings.TrimSpace(*input.AccessKeyID), 1, 500)
	}
	if input.SecretAccessKey != nil {
		connectorLength(&invalid, "secret_access_key", strings.TrimSpace(*input.SecretAccessKey), 1, 5000)
	}
	connectorOptionalLength(&invalid, "session_token", input.SessionToken, 0, 5000)
	connectorInterval(&invalid, input.SyncIntervalHours)
	if err := invalid.Err(); err != nil {
		return err
	}
	source, err := s.connectorLoadSource(ctx, r, p)
	if err != nil {
		return err
	}
	_, endpointSet := keys["endpoint_url"]
	_, tokenSet := keys["session_token"]
	spec, err := s.Connectors.PlanUpdate(ctx, source, input, endpointSet, tokenSet)
	if err != nil {
		return connectorFailure(err)
	}
	if err := connectors.Probe(ctx, spec.Config, spec.Credentials); err != nil {
		return connectorFailure(err)
	}

	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	updated, err := s.Connectors.ApplyUpdate(ctx, tx, source, spec)
	if err != nil {
		return connectorFailure(err)
	}
	fields := make([]string, 0, len(keys))
	for key := range keys {
		fields = append(fields, key)
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "connector."+p.Slug+"_source.update", "connector_source",
		source.ID.String(), map[string]any{"collection": updated.CollectionName, "root_id": updated.RootID,
			"fields": fields})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.Core.Live.Changed(hub.TopicConnectors, hub.TopicCollection(updated.CollectionID))
	return httpapi.WriteJSON(w, http.StatusOK, updated.Public())
}

func (s *AppState) handleDeleteConnectorSource(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if _, err := admin(r); err != nil {
		return err
	}
	p, err := connectorProvider(r)
	if err != nil {
		return err
	}
	source, err := s.connectorLoadSource(ctx, r, p)
	if err != nil {
		return err
	}
	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	paths, err := s.Connectors.DeleteSource(ctx, tx, source)
	if err != nil {
		return err
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "connector."+p.Slug+"_source.delete", "connector_source",
		source.ID.String(), map[string]any{"collection": source.CollectionName, "documents": len(paths)})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.Connectors.RemoveFiles(ctx, paths)
	s.Core.Live.Changed(hub.TopicConnectors, hub.TopicCollections, hub.TopicCollection(source.CollectionID))
	return httpapi.WriteJSON(w, http.StatusOK, model.Status{Status: "ok", Message: p.DisplayName + " source removed."})
}

func (s *AppState) handleSyncConnectorSource(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	principal, err := admin(r)
	if err != nil {
		return err
	}
	p, err := connectorProvider(r)
	if err != nil {
		return err
	}
	source, err := s.connectorLoadSource(ctx, r, p)
	if err != nil {
		return err
	}
	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	job, err := s.Connectors.CreateJob(ctx, tx, &source, model.TriggerManual, principal.UserID)
	if err != nil {
		return connectorFailure(err)
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "connector."+p.Slug+"_source.sync", "connector_sync_job",
		job.ID.String(), map[string]any{"source_id": source.ID.String()})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.Core.Live.Changed(hub.TopicConnectors, hub.TopicCollection(source.CollectionID))
	return httpapi.WriteJSON(w, http.StatusOK, job)
}
