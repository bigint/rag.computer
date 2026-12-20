package api

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/audit"
	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/store"
	"github.com/bigint/rag.computer/server/vault"
)

func (s *AppState) collectionsRoutes() httpapi.Routes {
	return httpapi.Routes{
		{Pattern: "GET /v1/collections", Handler: s.handleListCollections},
		{Pattern: "POST /v1/collections", Handler: s.handleCreateCollection},
		{Pattern: "GET /v1/collections/{name}", Handler: s.handleGetCollection},
		{Pattern: "PUT /v1/collections/{name}", Handler: s.handleUpdateCollection},
		{Pattern: "DELETE /v1/collections/{name}", Handler: s.handleDeleteCollection},
		{Pattern: "POST /v1/collections/{name}/truncate", Handler: s.handleTruncateCollection},
		{Pattern: "GET /v1/collections/{name}/stats", Handler: s.handleCollectionStats},
		{Pattern: "GET /v1/collections/{name}/analytics", Handler: s.handleCollectionAnalytics},
	}
}

func (s *AppState) handleListCollections(w http.ResponseWriter, r *http.Request) error {
	p, err := requireScope(r, "collection:read")
	if err != nil {
		return err
	}
	if err := forbidPinned(p); err != nil {
		return err
	}
	page, err := httpapi.ReadPage(r, 100, 1000)
	if err != nil {
		return err
	}
	ctx := r.Context()
	db := s.Core.Store.Read()
	where := []string{"TRUE"}
	var args []any
	if prefix := r.URL.Query().Get("name"); prefix != "" {
		args = append(args, collectionLikeEscaper.Replace(prefix)+"%")
		where = append(where, fmt.Sprintf("name ILIKE $%d", len(args)))
	}
	filter := strings.Join(where, " AND ")
	query := "SELECT " + catalog.Columns + " FROM collections WHERE " + filter
	pageArgs := append([]any(nil), args...)
	if page.Cursor != nil {
		pageArgs = append(pageArgs, page.Cursor.CreatedAt, page.Cursor.ID)
		query += fmt.Sprintf(" AND (created_at, id) < ($%d, $%d)", len(pageArgs)-1, len(pageArgs))
		pageArgs = append(pageArgs, page.Limit+1)
		query += fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d", len(pageArgs))
	} else {
		pageArgs = append(pageArgs, page.Limit+1, page.Offset)
		query += fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d OFFSET $%d", len(pageArgs)-1, len(pageArgs))
	}
	rows, err := db.Query(ctx, query, pageArgs...)
	if err != nil {
		return err
	}
	found, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*catalog.Collection, error) {
		return catalog.Scan(row)
	})
	if err != nil {
		return err
	}
	out := model.CollectionList{Collections: []model.Collection{}}
	if len(found) > page.Limit {
		found = found[:page.Limit]
		last := found[len(found)-1]
		next := httpapi.EncodeCursor(httpapi.Cursor{CreatedAt: last.CreatedAt, ID: last.ID})
		out.NextCursor = &next
	}
	for _, c := range found {
		out.Collections = append(out.Collections, collectionView(c))
	}
	if page.IncludeTotal {
		var total int
		if err := db.QueryRow(ctx, "SELECT count(*) FROM collections WHERE "+filter, args...).Scan(&total); err != nil {
			return err
		}
		out.Total = &total
	}
	return httpapi.WriteJSON(w, http.StatusOK, out)
}

func (s *AppState) handleGetCollection(w http.ResponseWriter, r *http.Request) error {
	p, err := requireScope(r, "collection:read")
	if err != nil {
		return err
	}
	name := r.PathValue("name")
	if err := enforceCollectionPin(p, name); err != nil {
		return err
	}
	c, err := collectionLoad(r.Context(), s.Core.Store.Read(), name)
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, collectionView(c))
}

func (s *AppState) handleCreateCollection(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, err := requireScope(r, "collection:write")
	if err != nil {
		return err
	}
	if err := forbidPinned(p); err != nil {
		return err
	}
	input, err := httpapi.ReadJSON[model.CollectionInput](r)
	if err != nil {
		return err
	}
	d, err := collectionCheckInput(input)
	if err != nil {
		return err
	}
	var exists bool
	err = s.Core.Store.Read().QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM collections WHERE name = $1)", input.Name).
		Scan(&exists)
	if err != nil {
		return err
	}
	if exists {
		return collectionErrTaken
	}
	emb, err := s.collectionResolveEmbedding(ctx, input)
	if err != nil {
		return err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	table := collectionVectorTable(id)
	metadata := input.Metadata
	if metadata == nil {
		metadata = map[string]any{}
	}
	var embeddingKey []byte
	var baseURL *string
	if emb.PresetID == nil {
		embeddingKey = s.Core.Vault.SealOptional(vault.BindingCollectionEmbeddingKey(id), emb.APIKey)
		baseURL = emb.BaseURL
	}
	rerankingKey := s.Core.Vault.SealOptional(vault.BindingCollectionRerankingKey(id),
		strings.TrimSpace(presetTextOf(input.RerankingAPIKey)))

	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	now := store.Now()
	created, err := catalog.Scan(tx.QueryRow(ctx,
		`INSERT INTO collections (id, name, description, vector_table, embedding_provider, embedding_model,
                embedding_api_key_sealed, embedding_base_url, embedding_preset_id, dimension, chunk_size, chunk_overlap,
                chunk_strategy, default_top_k, default_min_score, default_search_mode, reranking_enabled, reranking_model,
                reranking_api_key_sealed, multimodal_enabled, multimodal_enrichment_enabled, tenant_field,
                metadata_schema, metadata, created_at, updated_at)
         VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22,
                $23, $24, $25, $25)
         RETURNING `+catalog.Columns,
		id, input.Name, input.Description, table, emb.Provider, emb.Model,
		embeddingKey, baseURL, emb.PresetID, emb.Dimension, d.chunkSize, d.chunkOverlap,
		string(d.strategy), d.topK, input.DefaultMinScore, string(d.searchMode), input.RerankingEnabled, d.rerankingModel,
		rerankingKey, input.MultimodalEnabled, input.MultimodalEnrichmentEnabled, d.tenantField,
		input.MetadataSchema, metadata, now))
	if store.IsUnique(err) {
		return collectionErrTaken
	}
	if err != nil {
		return err
	}
	if err := s.Vectors.Create(ctx, tx, table, emb.Dimension); err != nil {
		return err
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "collection.create", "collection", id.String(), map[string]any{
		"name": created.Name, "provider": emb.Provider, "model": emb.Model, "dimension": emb.Dimension,
	})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.collectionChanged(id)
	s.collectionEmit(ctx, "collection.created", created.Name, map[string]any{
		"collection_id": id.String(), "name": created.Name, "provider": emb.Provider, "model": emb.Model,
		"dimension": emb.Dimension,
	})
	return httpapi.WriteJSON(w, http.StatusCreated, collectionView(created))
}
