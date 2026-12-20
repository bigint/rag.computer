package api

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"reflect"
	"unicode/utf8"

	"github.com/bigint/rag.computer/server/accesslog"
	"github.com/bigint/rag.computer/server/auth"
	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/hub"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/search"
	"github.com/bigint/rag.computer/server/settings"
	"github.com/bigint/rag.computer/server/vectors"
)

const (
	vectorScopeRead   = "vector:read"
	vectorScopeWrite  = "vector:write"
	vectorScopeDelete = "vector:delete"
	vectorMaxBody     = 64 << 20
	vectorEntryBytes  = 256
	vectorFloatBytes  = 24
	vectorStatusOK    = "ok"
)

func (s *AppState) vectorsRoutes() httpapi.Routes {
	return httpapi.Routes{
		{Pattern: "POST /v1/collections/{name}/vectors/upsert", Handler: s.handleVectorUpsert},
		{Pattern: "POST /v1/collections/{name}/vectors/delete", Handler: s.handleVectorDelete},
		{Pattern: "POST /v1/collections/{name}/vectors/fetch", Handler: s.handleVectorFetch},
	}
}

func (s *AppState) vectorTarget(r *http.Request, scope string) (*auth.Principal, *catalog.Collection, error) {
	p, err := requireScope(r, scope)
	if err != nil {
		return nil, nil, err
	}
	name := r.PathValue("name")
	if err := enforceCollectionPin(p, name); err != nil {
		return nil, nil, err
	}
	c, err := s.queryTarget(r.Context(), name)
	if err != nil {
		return nil, nil, err
	}
	return p, c, nil
}

func vectorTooMany(what string, limit int) error {
	return httpapi.ErrMessage(http.StatusRequestEntityTooLarge,
		fmt.Sprintf("Too many %s; the limit is %d.", what, limit))
}

func vectorUpsertBodyLimit(ctx context.Context, s *settings.Settings, dimension int) int {
	perEntry := vectorEntryBytes + dimension*vectorFloatBytes + 4*s.Int(ctx, settings.MaxVectorTextChars) +
		s.Int(ctx, settings.MaxVectorMetadataBytes)
	return min(vectorMaxBody, max(httpapi.MaxJSONBody, s.Int(ctx, settings.MaxVectorUpsertCount)*perEntry))
}

func (s *AppState) handleVectorUpsert(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, c, err := s.vectorTarget(r, vectorScopeWrite)
	if err != nil {
		return err
	}
	limits := s.Core.Settings
	req, err := httpapi.ReadJSONLimit[model.VectorUpsertRequest](r, vectorUpsertBodyLimit(ctx, limits, c.Dimension))
	if err != nil {
		return err
	}
	queryNoteCollection(r, accesslog.ActionVectorsUpsert, c.Name, map[string]any{"vector_count": len(req.Vectors)})
	if limit := limits.Int(ctx, settings.MaxVectorUpsertCount); len(req.Vectors) > limit {
		return vectorTooMany("vectors", limit)
	}
	chunks, err := vectorUpsertChunks(ctx, limits, p, c, req.Vectors)
	if err != nil {
		return err
	}
	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	if err := s.Vectors.Insert(ctx, tx, c, chunks); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.Core.Live.Changed(hub.TopicCollection(c.ID))
	queryNote(r, map[string]any{"upserted": len(chunks)})
	return httpapi.WriteJSON(w, http.StatusOK, model.VectorUpsertResponse{Status: vectorStatusOK, Upserted: len(chunks)})
}

func vectorUpsertChunks(ctx context.Context, limits *settings.Settings, p *auth.Principal, c *catalog.Collection,
	entries []model.VectorEntry) ([]vectors.Chunk, error) {
	maxText := limits.Int(ctx, settings.MaxVectorTextChars)
	maxMetadata := limits.Int(ctx, settings.MaxVectorMetadataBytes)
	tenantField := queryTenantField(c)
	var invalid form.FieldErrors
	for i, entry := range entries {
		if entry.ID == "" {
			invalid.Add(fmt.Sprintf("vectors.%d.id", i), "Enter an id.")
		}
	}
	if err := invalid.Err(); err != nil {
		return nil, err
	}
	chunks := make([]vectors.Chunk, len(entries))
	for i, entry := range entries {
		if len(entry.Embedding) != c.Dimension {
			return nil, httpapi.ErrMessage(http.StatusBadRequest,
				fmt.Sprintf("vectors[%d].embedding has %d dimensions; this collection expects %d.",
					i, len(entry.Embedding), c.Dimension))
		}
		if utf8.RuneCountInString(entry.Text) > maxText {
			return nil, httpapi.ErrMessage(http.StatusRequestEntityTooLarge,
				fmt.Sprintf("vectors[%d].text is too large; the limit is %d characters.", i, maxText))
		}
		encoded, err := json.Marshal(entry.Metadata)
		if err != nil {
			return nil, httpapi.ErrUnreadable
		}
		if len(encoded) > maxMetadata {
			return nil, httpapi.ErrMessage(http.StatusRequestEntityTooLarge,
				fmt.Sprintf("vectors[%d].metadata is too large; the limit is %d bytes.", i, maxMetadata))
		}
		metadata, err := tenantMetadata(p, tenantField, entry.Metadata)
		if err != nil {
			return nil, err
		}
		if metadata == nil {
			metadata = map[string]any{}
		}
		chunks[i] = vectors.Chunk{ID: entry.ID, Text: entry.Text, Metadata: metadata, Embedding: entry.Embedding}
	}
	return chunks, nil
}

func (s *AppState) handleVectorDelete(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, c, err := s.vectorTarget(r, vectorScopeDelete)
	if err != nil {
		return err
	}
	req, err := httpapi.ReadJSON[model.VectorDeleteRequest](r)
	if err != nil {
		return err
	}
	queryNoteCollection(r, accesslog.ActionVectorsDelete, c.Name, map[string]any{"vector_count": len(req.IDs)})
	if limit := s.Core.Settings.Int(ctx, settings.MaxVectorDeleteCount); len(req.IDs) > limit {
		return vectorTooMany("vector ids", limit)
	}
	switch {
	case len(req.IDs) > 0 && len(req.Filter) > 0:
		return form.Invalid("filter", "Send ids or a filter, not both.")
	case len(req.IDs) == 0 && len(req.Filter) == 0:
		return httpapi.WriteJSON(w, http.StatusOK, model.VectorDeleteResponse{Status: vectorStatusOK, Deleted: 0})
	}
	filter, err := vectorDeletionFilter(p, queryTenantField(c), req)
	if err != nil {
		return err
	}
	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	var deleted int64
	if filter == nil {
		deleted, err = s.Vectors.DeleteIDs(ctx, tx, c, req.IDs)
	} else {
		deleted, err = s.Vectors.DeleteFilter(ctx, tx, c, filter)
	}
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	if deleted > 0 {
		s.Core.Live.Changed(hub.TopicCollection(c.ID))
	}
	queryNote(r, map[string]any{"deleted": deleted})
	return httpapi.WriteJSON(w, http.StatusOK, model.VectorDeleteResponse{Status: vectorStatusOK, Deleted: int(deleted)})
}

func vectorDeletionFilter(p *auth.Principal, tenantField string, req model.VectorDeleteRequest) (*vectors.Filter, error) {
	forced, err := tenantFilter(p, tenantField)
	if err != nil {
		return nil, err
	}
	if len(forced) == 0 {
		if len(req.IDs) > 0 {
			return nil, nil
		}
		return vectors.ParseFilter(req.Filter)
	}
	requested := req.Filter
	if len(req.IDs) > 0 {
		requested = map[string]any{"id": map[string]any{"$in": vectorIDList(req.IDs)}}
	}
	if value, named := requested[tenantField]; named && value != p.Tenant && !reflect.DeepEqual(value, forced[tenantField]) {
		return nil, form.Invalid("filter",
			fmt.Sprintf("This API key only reaches its own tenant, so leave %s out of the filter.", tenantField))
	}
	return vectors.ParseFilter(search.MergeFilters(requested, forced))
}

func vectorIDList(ids []string) []any {
	items := make([]any, len(ids))
	for i, id := range ids {
		items[i] = id
	}
	return items
}

func (s *AppState) handleVectorFetch(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, c, err := s.vectorTarget(r, vectorScopeRead)
	if err != nil {
		return err
	}
	req, err := httpapi.ReadJSON[model.VectorFetchRequest](r)
	if err != nil {
		return err
	}
	if limit := s.Core.Settings.Int(ctx, settings.MaxVectorUpsertCount); len(req.IDs) > limit {
		return vectorTooMany("vector ids", limit)
	}
	tenantField := queryTenantField(c)
	if _, err := tenantFilter(p, tenantField); err != nil {
		return err
	}
	chunks, err := s.Vectors.Fetch(ctx, c, req.IDs)
	if err != nil {
		return err
	}
	records := make([]model.VectorRecord, 0, len(chunks))
	for _, chunk := range chunks {
		if !tenantAllows(p, tenantField, chunk.Metadata) {
			continue
		}
		records = append(records, model.VectorRecord{
			ID:         chunk.ID,
			DocumentID: chunk.DocumentID,
			ChunkIndex: chunk.ChunkIndex,
			Text:       chunk.Text,
			Metadata:   chunk.Metadata,
			Embedding:  chunk.Embedding,
		})
	}
	return httpapi.WriteJSON(w, http.StatusOK, model.VectorFetchResponse{Vectors: records})
}
