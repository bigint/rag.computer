package model

import (
	"github.com/google/uuid"
)

type SearchMode string

const (
	SearchSemantic SearchMode = "semantic"
	SearchKeyword  SearchMode = "keyword"
	SearchHybrid   SearchMode = "hybrid"
)

type QueryRequest struct {
	Query      string         `json:"query"`
	TopK       *int           `json:"top_k,omitempty"`
	Filters    map[string]any `json:"filters,omitempty"`
	MinScore   *float64       `json:"min_score,omitempty"`
	SearchMode *SearchMode    `json:"search_mode,omitempty"`
	Rerank     *bool          `json:"rerank,omitempty"`
	Multimodal bool           `json:"multimodal,omitempty"`
	SkipCache  bool           `json:"skip_cache,omitempty"`
}

type MultimodalElementRef struct {
	ID       uuid.UUID `json:"id"`
	Kind     string    `json:"kind"`
	PageNo   *int      `json:"page_no"`
	Text     string    `json:"text"`
	Summary  *string   `json:"summary"`
	AssetURL *string   `json:"asset_url"`
}

type QueryResult struct {
	ID                 string                 `json:"id"`
	Text               string                 `json:"text"`
	Score              float64                `json:"score"`
	DocumentID         *uuid.UUID             `json:"document_id"`
	DocumentFilename   *string                `json:"document_filename"`
	ChunkIndex         int                    `json:"chunk_index"`
	PageNo             *int                   `json:"page_no"`
	CharStart          *int                   `json:"char_start"`
	CharEnd            *int                   `json:"char_end"`
	MultimodalElements []MultimodalElementRef `json:"multimodal_elements"`
	Metadata           map[string]any         `json:"metadata"`
	Collection         *string                `json:"collection,omitempty"`
}

type QueryTimings struct {
	EmbedMs  float64 `json:"embed_ms"`
	SearchMs float64 `json:"search_ms"`
	RerankMs float64 `json:"rerank_ms"`
	CacheMs  float64 `json:"cache_ms"`
	TotalMs  float64 `json:"total_ms"`
	CacheHit bool    `json:"cache_hit"`
}

type QueryResponse struct {
	Results    []QueryResult `json:"results"`
	Query      string        `json:"query"`
	Collection string        `json:"collection"`
	Total      int           `json:"total"`
	Timings    *QueryTimings `json:"timings,omitempty"`
}

type MultiQueryRequest struct {
	QueryRequest
	Collections []string `json:"collections"`
}

type MultiQueryResponse struct {
	Results     []QueryResult `json:"results"`
	Query       string        `json:"query"`
	Collections []string      `json:"collections"`
	Total       int           `json:"total"`
}

type BatchQueryItem struct {
	QueryRequest
	Collection string `json:"collection"`
}

type BatchQueryRequest struct {
	Queries []BatchQueryItem `json:"queries"`
}

type BatchQueryResponse struct {
	Results []QueryResponse `json:"results"`
}

func queryDeclarations() []declaration {
	return []declaration{
		enumOf(SearchSemantic, SearchKeyword, SearchHybrid),
		typeOf(QueryRequest{}),
		typeOf(MultimodalElementRef{}),
		typeOf(QueryResult{}),
		typeOf(QueryTimings{}),
		typeOf(QueryResponse{}),
		typeOf(MultiQueryRequest{}),
		typeOf(MultiQueryResponse{}),
		typeOf(BatchQueryItem{}),
		typeOf(BatchQueryRequest{}),
		typeOf(BatchQueryResponse{}),
	}
}
