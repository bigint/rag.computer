package catalog

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/store"
)

var ErrNotFound = errors.New("No such collection.")

type Collection struct {
	ID                          uuid.UUID
	Name                        string
	Description                 string
	VectorTable                 string
	EmbeddingProvider           string
	EmbeddingModel              string
	EmbeddingAPIKeySealed       []byte
	EmbeddingBaseURL            *string
	EmbeddingPresetID           *uuid.UUID
	Dimension                   int
	ChunkSize                   int
	ChunkOverlap                int
	ChunkStrategy               string
	DocumentCount               int
	DefaultTopK                 int
	DefaultMinScore             *float64
	DefaultSearchMode           string
	RerankingEnabled            bool
	RerankingModel              string
	RerankingAPIKeySealed       []byte
	MultimodalEnabled           bool
	MultimodalEnrichmentEnabled bool
	TenantField                 *string
	MetadataSchema              map[string]any
	Metadata                    map[string]any
	CreatedAt                   time.Time
	UpdatedAt                   time.Time
}

const Columns = `id, name, description, vector_table, embedding_provider, embedding_model,
embedding_api_key_sealed, embedding_base_url, embedding_preset_id, dimension, chunk_size, chunk_overlap,
chunk_strategy, document_count, default_top_k, default_min_score, default_search_mode, reranking_enabled,
reranking_model, reranking_api_key_sealed, multimodal_enabled, multimodal_enrichment_enabled, tenant_field,
metadata_schema, metadata, created_at, updated_at`

func Scan(row pgx.Row) (*Collection, error) {
	var c Collection
	err := row.Scan(&c.ID, &c.Name, &c.Description, &c.VectorTable, &c.EmbeddingProvider, &c.EmbeddingModel,
		&c.EmbeddingAPIKeySealed, &c.EmbeddingBaseURL, &c.EmbeddingPresetID, &c.Dimension, &c.ChunkSize,
		&c.ChunkOverlap, &c.ChunkStrategy, &c.DocumentCount, &c.DefaultTopK, &c.DefaultMinScore,
		&c.DefaultSearchMode, &c.RerankingEnabled, &c.RerankingModel, &c.RerankingAPIKeySealed,
		&c.MultimodalEnabled, &c.MultimodalEnrichmentEnabled, &c.TenantField, &c.MetadataSchema, &c.Metadata,
		&c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if c.Metadata == nil {
		c.Metadata = map[string]any{}
	}
	return &c, nil
}

func ByName(ctx context.Context, db store.DB, name string) (*Collection, error) {
	return Scan(db.QueryRow(ctx, "SELECT "+Columns+" FROM collections WHERE name = $1", name))
}

func ByID(ctx context.Context, db store.DB, id uuid.UUID) (*Collection, error) {
	return Scan(db.QueryRow(ctx, "SELECT "+Columns+" FROM collections WHERE id = $1", id))
}

func ByNameForUpdate(ctx context.Context, tx store.Tx, name string) (*Collection, error) {
	return Scan(tx.QueryRow(ctx, "SELECT "+Columns+" FROM collections WHERE name = $1 FOR UPDATE", name))
}
