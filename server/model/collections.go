package model

import (
	"time"

	"github.com/google/uuid"
)

type ChunkStrategy string

const (
	ChunkParagraph ChunkStrategy = "paragraph"
	ChunkRecursive ChunkStrategy = "recursive"
)

type VectorIndex string

const (
	VectorIndexHNSW  VectorIndex = "hnsw"
	VectorIndexExact VectorIndex = "exact"
)

type Collection struct {
	ID                          uuid.UUID         `json:"id"`
	Name                        string            `json:"name"`
	Description                 string            `json:"description"`
	EmbeddingProvider           EmbeddingProvider `json:"embedding_provider"`
	EmbeddingModel              string            `json:"embedding_model"`
	Dimension                   int               `json:"dimension"`
	ChunkSize                   int               `json:"chunk_size"`
	ChunkOverlap                int               `json:"chunk_overlap"`
	ChunkStrategy               ChunkStrategy     `json:"chunk_strategy"`
	TenantField                 *string           `json:"tenant_field"`
	HasMetadataSchema           bool              `json:"has_metadata_schema"`
	DocumentCount               int               `json:"document_count"`
	HasAPIKey                   bool              `json:"has_api_key"`
	EmbeddingPresetID           *uuid.UUID        `json:"embedding_preset_id"`
	RerankingEnabled            bool              `json:"reranking_enabled"`
	RerankingModel              string            `json:"reranking_model"`
	HasRerankingAPIKey          bool              `json:"has_reranking_api_key"`
	MultimodalEnabled           bool              `json:"multimodal_enabled"`
	MultimodalEnrichmentEnabled bool              `json:"multimodal_enrichment_enabled"`
	DefaultTopK                 int               `json:"default_top_k"`
	DefaultMinScore             *float64          `json:"default_min_score"`
	DefaultSearchMode           SearchMode        `json:"default_search_mode"`
	VectorIndex                 VectorIndex       `json:"vector_index"`
	Metadata                    map[string]any    `json:"metadata"`
	CreatedAt                   time.Time         `json:"created_at"`
	UpdatedAt                   time.Time         `json:"updated_at"`
}

type CollectionList struct {
	Collections []Collection `json:"collections"`
	Total       *int         `json:"total"`
	NextCursor  *string      `json:"next_cursor"`
}

type CollectionInput struct {
	Name                        string             `json:"name"`
	Description                 string             `json:"description,omitempty"`
	EmbeddingPresetID           *string            `json:"embedding_preset_id,omitempty" ts:"nullable"`
	EmbeddingProvider           *EmbeddingProvider `json:"embedding_provider,omitempty" ts:"nullable"`
	EmbeddingModel              *string            `json:"embedding_model,omitempty" ts:"nullable"`
	EmbeddingAPIKey             *string            `json:"embedding_api_key,omitempty" ts:"nullable"`
	EmbeddingBaseURL            *string            `json:"embedding_base_url,omitempty" ts:"nullable"`
	Dimension                   *int               `json:"dimension,omitempty" ts:"nullable"`
	ChunkSize                   *int               `json:"chunk_size,omitempty"`
	ChunkOverlap                *int               `json:"chunk_overlap,omitempty"`
	ChunkStrategy               *ChunkStrategy     `json:"chunk_strategy,omitempty"`
	TenantField                 *string            `json:"tenant_field,omitempty" ts:"nullable"`
	MetadataSchema              map[string]any     `json:"metadata_schema,omitempty" ts:"nullable"`
	Metadata                    map[string]any     `json:"metadata,omitempty"`
	RerankingEnabled            bool               `json:"reranking_enabled,omitzero"`
	RerankingModel              *string            `json:"reranking_model,omitempty"`
	RerankingAPIKey             *string            `json:"reranking_api_key,omitempty" ts:"nullable"`
	MultimodalEnabled           bool               `json:"multimodal_enabled,omitzero"`
	MultimodalEnrichmentEnabled bool               `json:"multimodal_enrichment_enabled,omitzero"`
	DefaultTopK                 *int               `json:"default_top_k,omitempty"`
	DefaultMinScore             *float64           `json:"default_min_score,omitempty" ts:"nullable"`
	DefaultSearchMode           *SearchMode        `json:"default_search_mode,omitempty"`
}

type CollectionUpdate struct {
	Description                 *string        `json:"description,omitempty" ts:"nullable"`
	Metadata                    map[string]any `json:"metadata,omitempty" ts:"nullable"`
	EmbeddingAPIKey             *string        `json:"embedding_api_key,omitempty" ts:"nullable"`
	RerankingEnabled            *bool          `json:"reranking_enabled,omitempty" ts:"nullable"`
	RerankingModel              *string        `json:"reranking_model,omitempty" ts:"nullable"`
	RerankingAPIKey             *string        `json:"reranking_api_key,omitempty" ts:"nullable"`
	MultimodalEnabled           *bool          `json:"multimodal_enabled,omitempty" ts:"nullable"`
	MultimodalEnrichmentEnabled *bool          `json:"multimodal_enrichment_enabled,omitempty" ts:"nullable"`
	DefaultTopK                 *int           `json:"default_top_k,omitempty" ts:"nullable"`
	DefaultMinScore             *float64       `json:"default_min_score,omitempty" ts:"nullable"`
	DefaultSearchMode           *SearchMode    `json:"default_search_mode,omitempty" ts:"nullable"`
	ChunkStrategy               *ChunkStrategy `json:"chunk_strategy,omitempty" ts:"nullable"`
	MetadataSchema              map[string]any `json:"metadata_schema,omitempty" ts:"nullable"`
}

type VectorTableStats struct {
	Rows       int64       `json:"rows"`
	TableBytes int64       `json:"table_bytes"`
	Index      VectorIndex `json:"index"`
}

type CollectionStats struct {
	Collection     string           `json:"collection"`
	DocumentCount  int64            `json:"document_count"`
	TotalChunks    int64            `json:"total_chunks"`
	TotalTokens    int64            `json:"total_tokens"`
	TotalSizeBytes int64            `json:"total_size_bytes"`
	StatusCounts   map[string]int64 `json:"status_counts"`
	Vectors        VectorTableStats `json:"vectors"`
}

func collectionsDeclarations() []declaration {
	return []declaration{
		enumOf(ChunkParagraph, ChunkRecursive),
		enumOf(VectorIndexHNSW, VectorIndexExact),
		typeOf(Collection{}),
		typeOf(CollectionList{}),
		typeOf(CollectionInput{}),
		typeOf(CollectionUpdate{}),
		typeOf(VectorTableStats{}),
		typeOf(CollectionStats{}),
	}
}
