package api

import (
	"maps"
	"math"
	"net/http"
	"slices"

	"github.com/bigint/rag.computer/server/accesslog"
	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/model"
)

const (
	queryDefaultTopK       = 10
	queryLoggedHashesLimit = 50
)

func queryRequestMetadata(query string, filters map[string]any, extra map[string]any) map[string]any {
	metadata := accesslog.QueryFingerprint(query)
	maps.Copy(metadata, accesslog.FilterSummary(filters))
	maps.Copy(metadata, extra)
	return metadata
}

func queryLoggedValue[T any](value *T) any {
	if value == nil {
		return nil
	}
	return *value
}

func queryNoteCollection(r *http.Request, action, name string, metadata map[string]any) {
	accesslog.Annotate(r.Context(), accesslog.Annotation{
		Action:         action,
		ResourceType:   "collection",
		ResourceID:     name,
		CollectionName: name,
		Metadata:       metadata,
	})
}

func queryNote(r *http.Request, metadata map[string]any) {
	accesslog.Annotate(r.Context(), accesslog.Annotation{Metadata: metadata})
}

func queryEffectiveSettings(c *catalog.Collection, req model.QueryRequest) map[string]any {
	topK := c.DefaultTopK
	if req.TopK != nil {
		topK = *req.TopK
	}
	minScore := c.DefaultMinScore
	if req.MinScore != nil {
		minScore = req.MinScore
	}
	mode := model.SearchMode(c.DefaultSearchMode)
	if req.SearchMode != nil {
		mode = *req.SearchMode
	}
	return map[string]any{"top_k": topK, "search_mode": string(mode), "min_score": queryLoggedValue(minScore)}
}

func queryOutcomeMetadata(response model.QueryResponse) map[string]any {
	metadata := map[string]any{"result_count": response.Total, "latency_ms": nil, "cache_hit": false, "avg_score": nil}
	if response.Timings != nil {
		metadata["latency_ms"] = response.Timings.TotalMs
		metadata["cache_hit"] = response.Timings.CacheHit
	}
	if len(response.Results) > 0 {
		sum := 0.0
		for _, result := range response.Results {
			sum += result.Score
		}
		metadata["avg_score"] = math.Round(sum/float64(len(response.Results))*1e4) / 1e4
	}
	return metadata
}

func queryMultiMetadata(req model.MultiQueryRequest) map[string]any {
	topK := queryDefaultTopK
	if req.TopK != nil {
		topK = *req.TopK
	}
	mode := model.SearchSemantic
	if req.SearchMode != nil {
		mode = *req.SearchMode
	}
	collections := req.Collections
	if collections == nil {
		collections = []string{}
	}
	return queryRequestMetadata(req.Query, req.Filters, map[string]any{
		"collections":      collections,
		"collection_count": len(collections),
		"top_k":            topK,
		"search_mode":      string(mode),
		"skip_cache":       req.SkipCache,
	})
}

func queryCollectionsHit(results []model.QueryResult) []string {
	hit := map[string]struct{}{}
	for _, result := range results {
		if result.Collection != nil {
			hit[*result.Collection] = struct{}{}
		}
	}
	return slices.Sorted(maps.Keys(hit))
}

func queryBatchMetadata(req model.BatchQueryRequest) map[string]any {
	collections := map[string]struct{}{}
	hashes := make([]any, len(req.Queries))
	skipped := 0
	for i, item := range req.Queries {
		collections[item.Collection] = struct{}{}
		hashes[i] = accesslog.QueryFingerprint(item.Query)["query_hash"]
		if item.SkipCache {
			skipped++
		}
	}
	return map[string]any{
		"batch_size":       len(req.Queries),
		"collections":      slices.Sorted(maps.Keys(collections)),
		"query_hashes":     hashes,
		"skip_cache_count": skipped,
	}
}

func queryBatchOutcome(response model.BatchQueryResponse) map[string]any {
	total := 0
	for _, item := range response.Results {
		total += item.Total
	}
	return map[string]any{"result_count": total, "completed_queries": len(response.Results)}
}

func queryEvaluationMetadata(req model.EvaluationRequest) map[string]any {
	topK := req.TopK
	if topK == 0 {
		topK = queryDefaultTopK
	}
	mode := model.SearchSemantic
	if req.SearchMode != nil {
		mode = *req.SearchMode
	}
	cases := req.Cases[:min(len(req.Cases), queryLoggedHashesLimit)]
	hashes := make([]any, len(cases))
	for i, evalCase := range cases {
		hashes[i] = accesslog.QueryFingerprint(evalCase.Query)["query_hash"]
	}
	return map[string]any{
		"case_count":   len(req.Cases),
		"search_mode":  string(mode),
		"top_k":        topK,
		"query_hashes": hashes,
	}
}
