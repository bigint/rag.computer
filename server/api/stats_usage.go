package api

import (
	"context"
	"math"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/store"
)

const (
	statsDefaultWindow = 30
	statsMaxWindow     = 365
	statsTopQueries    = 10
)

var statsEmbeddingRates = map[string]float64{
	"text-embedding-3-small":        0.02,
	"text-embedding-3-large":        0.13,
	"text-embedding-ada-002":        0.10,
	"embed-english-v3.0":            0.10,
	"embed-multilingual-v3.0":       0.10,
	"embed-english-light-v3.0":      0.02,
	"embed-multilingual-light-v3.0": 0.02,
}

func statsRound(value float64, places int) float64 {
	scale := math.Pow(10, float64(places))
	return math.Round(value*scale) / scale
}

func (s *AppState) handleStatsUsage(w http.ResponseWriter, r *http.Request) error {
	p, err := requireScope(r, "audit:read")
	if err != nil {
		return err
	}
	if err := forbidPinned(p); err != nil {
		return err
	}
	days, ok := httpapi.QueryInt(r.URL.Query(), "window_days", statsDefaultWindow)
	if !ok || days < 1 || days > statsMaxWindow {
		return form.Invalid("window_days", "must be a whole number from 1 to 365")
	}
	usage, err := statsUsageOver(r.Context(), s.Core.Store.Read(), days)
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, usage)
}

type statsQueryTally struct {
	count   int64
	latency float64
}

func statsUsageOver(ctx context.Context, db store.DB, days int) (model.Usage, error) {
	out := model.Usage{WindowDays: days, Timeline: []model.UsageDay{}, ByCollection: []model.CollectionUsage{}}
	rows, err := db.Query(ctx,
		`SELECT collection_name, count(*), COALESCE(avg(latency_ms), 0)::float8
         FROM query_log WHERE created_at > now() - make_interval(days => $1) GROUP BY collection_name`, days)
	if err != nil {
		return out, err
	}
	tallies := map[string]statsQueryTally{}
	var name string
	var tally statsQueryTally
	_, err = pgx.ForEachRow(rows, []any{&name, &tally.count, &tally.latency}, func() error {
		tallies[name] = tally
		return nil
	})
	if err != nil {
		return out, err
	}
	rows, err = db.Query(ctx,
		`SELECT date_trunc('day', created_at), count(*), COALESCE(avg(latency_ms), 0)::float8
         FROM query_log WHERE created_at > now() - make_interval(days => $1) GROUP BY 1 ORDER BY 1`, days)
	if err != nil {
		return out, err
	}
	var day model.UsageDay
	_, err = pgx.ForEachRow(rows, []any{&day.Date, &day.Queries, &day.AvgLatencyMS}, func() error {
		day.AvgLatencyMS = statsRound(day.AvgLatencyMS, 2)
		out.Timeline = append(out.Timeline, day)
		return nil
	})
	if err != nil {
		return out, err
	}
	rows, err = db.Query(ctx,
		`SELECT c.name, c.embedding_model, count(d.id), COALESCE(sum(d.chunk_count), 0)::bigint,
                COALESCE(sum(d.file_size), 0)::bigint, COALESCE(sum(d.token_count), 0)::bigint
         FROM collections c LEFT JOIN documents d ON d.collection_id = c.id
         GROUP BY c.id, c.name, c.embedding_model ORDER BY 5 DESC, c.name`)
	if err != nil {
		return out, err
	}
	var row model.CollectionUsage
	var embeddingModel string
	var cost, weightedLatency float64
	_, err = pgx.ForEachRow(rows,
		[]any{&row.Collection, &embeddingModel, &row.Documents, &row.Chunks, &row.StorageBytes, &row.EmbeddingTokens},
		func() error {
			collectionCost := float64(row.EmbeddingTokens) / 1_000_000 * statsEmbeddingRates[embeddingModel]
			row.EmbeddingCostUSDEstimate = statsRound(collectionCost, 4)
			queries := tallies[row.Collection]
			row.Queries = queries.count
			row.AvgLatencyMS = statsRound(queries.latency, 2)
			out.ByCollection = append(out.ByCollection, row)
			out.QueriesTotal += row.Queries
			out.DocumentsTotal += row.Documents
			out.ChunksTotal += row.Chunks
			out.StorageBytesTotal += row.StorageBytes
			out.EmbeddingTokensTotal += row.EmbeddingTokens
			cost += collectionCost
			weightedLatency += float64(row.Queries) * row.AvgLatencyMS
			return nil
		})
	if err != nil {
		return out, err
	}
	out.QueriesPerDayAvg = statsRound(float64(out.QueriesTotal)/float64(max(1, days)), 2)
	out.EmbeddingCostUSDEstimate = statsRound(cost, 4)
	if out.QueriesTotal > 0 {
		out.AvgLatencyMS = statsRound(weightedLatency/float64(out.QueriesTotal), 2)
	}
	return out, nil
}

func (s *AppState) handleCollectionAnalytics(w http.ResponseWriter, r *http.Request) error {
	p, err := requireScope(r, "collection:read")
	if err != nil {
		return err
	}
	name := r.PathValue("name")
	if err := enforceCollectionPin(p, name); err != nil {
		return err
	}
	ctx := r.Context()
	db := s.Core.Store.Read()
	if _, err := collectionLoad(ctx, db, name); err != nil {
		return err
	}
	out := model.Analytics{Collection: name, TopQueries: []model.TopQuery{}}
	periods := []struct {
		days   int
		target *model.PeriodStats
	}{{1, &out.Period24h}, {7, &out.Period7d}, {30, &out.Period30d}}
	for _, period := range periods {
		stats := period.target
		err := db.QueryRow(ctx,
			`SELECT count(*), COALESCE(avg(latency_ms), 0)::float8, COALESCE(avg(avg_score), 0)::float8,
                    COALESCE(avg(result_count), 0)::float8
             FROM query_log WHERE collection_name = $1 AND created_at > now() - make_interval(days => $2)`,
			name, period.days).
			Scan(&stats.QueryCount, &stats.AvgLatencyMS, &stats.AvgScore, &stats.AvgResultCount)
		if err != nil {
			return err
		}
		stats.AvgLatencyMS = statsRound(stats.AvgLatencyMS, 2)
		stats.AvgScore = statsRound(stats.AvgScore, 4)
		stats.AvgResultCount = statsRound(stats.AvgResultCount, 1)
	}
	rows, err := db.Query(ctx,
		`SELECT query, count(*) FROM query_log
         WHERE collection_name = $1 AND created_at > now() - make_interval(days => 7)
         GROUP BY query ORDER BY 2 DESC, query LIMIT $2`, name, statsTopQueries)
	if err != nil {
		return err
	}
	var top model.TopQuery
	_, err = pgx.ForEachRow(rows, []any{&top.Query, &top.Count}, func() error {
		out.TopQueries = append(out.TopQueries, top)
		return nil
	})
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, out)
}
