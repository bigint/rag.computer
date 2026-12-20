package model

import (
	"time"
)

type UsageDay struct {
	Date         time.Time `json:"date"`
	Queries      int64     `json:"queries"`
	AvgLatencyMS float64   `json:"avg_latency_ms"`
}

type CollectionUsage struct {
	Collection               string  `json:"collection"`
	Documents                int64   `json:"documents"`
	Chunks                   int64   `json:"chunks"`
	StorageBytes             int64   `json:"storage_bytes"`
	EmbeddingTokens          int64   `json:"embedding_tokens"`
	EmbeddingCostUSDEstimate float64 `json:"embedding_cost_usd_estimate"`
	Queries                  int64   `json:"queries"`
	AvgLatencyMS             float64 `json:"avg_latency_ms"`
}

type Usage struct {
	WindowDays               int               `json:"window_days"`
	QueriesTotal             int64             `json:"queries_total"`
	QueriesPerDayAvg         float64           `json:"queries_per_day_avg"`
	DocumentsTotal           int64             `json:"documents_total"`
	ChunksTotal              int64             `json:"chunks_total"`
	StorageBytesTotal        int64             `json:"storage_bytes_total"`
	EmbeddingTokensTotal     int64             `json:"embedding_tokens_total"`
	EmbeddingCostUSDEstimate float64           `json:"embedding_cost_usd_estimate"`
	AvgLatencyMS             float64           `json:"avg_latency_ms"`
	Timeline                 []UsageDay        `json:"timeline"`
	ByCollection             []CollectionUsage `json:"by_collection"`
}

type PeriodStats struct {
	QueryCount     int64   `json:"query_count"`
	AvgLatencyMS   float64 `json:"avg_latency_ms"`
	AvgScore       float64 `json:"avg_score"`
	AvgResultCount float64 `json:"avg_result_count"`
}

type TopQuery struct {
	Query string `json:"query"`
	Count int64  `json:"count"`
}

type Analytics struct {
	Collection string      `json:"collection"`
	Period24h  PeriodStats `json:"period_24h"`
	Period7d   PeriodStats `json:"period_7d"`
	Period30d  PeriodStats `json:"period_30d"`
	TopQueries []TopQuery  `json:"top_queries"`
}

func usageDeclarations() []declaration {
	return []declaration{
		typeOf(UsageDay{}),
		typeOf(CollectionUsage{}),
		typeOf(Usage{}),
		typeOf(PeriodStats{}),
		typeOf(TopQuery{}),
		typeOf(Analytics{}),
	}
}
