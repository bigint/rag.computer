package search

import (
	"context"
	"log/slog"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/bigint/rag.computer/server/core"
	"github.com/bigint/rag.computer/server/store"
	"github.com/bigint/rag.computer/server/vectors"
)

const (
	queryLogQueue     = 5000
	queryLogBatch     = 100
	queryLogInterval  = 250 * time.Millisecond
	queryLogTimeout   = 10 * time.Second
	queryLogMaxLength = 500
)

type queryLogRow struct {
	collectionID   uuid.UUID
	collectionName string
	query          string
	topK           int
	resultCount    int
	avgScore       *float64
	latencyMs      float64
	searchMode     string
	createdAt      time.Time
}

type queryLog struct {
	core  *core.Core
	once  sync.Once
	queue chan queryLogRow
}

func newQueryLog(c *core.Core) *queryLog {
	return &queryLog{core: c, queue: make(chan queryLogRow, queryLogQueue)}
}

func truncateRunes(text string, limit int) string {
	if utf8.RuneCountInString(text) <= limit {
		return text
	}
	runes := []rune(text)
	return string(runes[:limit])
}

func (l *queryLog) record(p plan, hits []vectors.Hit, latencyMs float64) {
	if l == nil || l.core == nil {
		return
	}
	row := queryLogRow{
		collectionID:   p.collection.ID,
		collectionName: p.collection.Name,
		query:          truncateRunes(p.query, queryLogMaxLength),
		topK:           p.topK,
		resultCount:    len(hits),
		latencyMs:      latencyMs,
		searchMode:     string(p.mode),
		createdAt:      store.Now(),
	}
	if len(hits) > 0 {
		total := 0.0
		for _, hit := range hits {
			total += hit.Score
		}
		average := total / float64(len(hits))
		row.avgScore = &average
	}
	l.once.Do(func() { go l.flush(context.Background()) })
	select {
	case l.queue <- row:
	default:
		slog.Warn("drop a query log row; the queue is full", "collection", row.collectionName)
	}
}

func (l *queryLog) flush(ctx context.Context) {
	ticker := time.NewTicker(queryLogInterval)
	defer ticker.Stop()
	batch := make([]queryLogRow, 0, queryLogBatch)
	for {
		select {
		case <-ctx.Done():
			return
		case row := <-l.queue:
			batch = append(batch, row)
			if len(batch) >= queryLogBatch {
				l.write(ctx, batch)
				batch = batch[:0]
			}
		case <-ticker.C:
			if len(batch) > 0 {
				l.write(ctx, batch)
				batch = batch[:0]
			}
		}
	}
}

func (l *queryLog) write(ctx context.Context, batch []queryLogRow) {
	ctx, cancel := context.WithTimeout(ctx, queryLogTimeout)
	defer cancel()
	var (
		collectionIDs = make([]uuid.UUID, len(batch))
		names         = make([]string, len(batch))
		queries       = make([]string, len(batch))
		topKs         = make([]int32, len(batch))
		counts        = make([]int32, len(batch))
		scores        = make([]*float64, len(batch))
		latencies     = make([]float64, len(batch))
		modes         = make([]string, len(batch))
		times         = make([]time.Time, len(batch))
	)
	for i, row := range batch {
		collectionIDs[i] = row.collectionID
		names[i] = row.collectionName
		queries[i] = row.query
		topKs[i] = int32(row.topK)
		counts[i] = int32(row.resultCount)
		scores[i] = row.avgScore
		latencies[i] = row.latencyMs
		modes[i] = row.searchMode
		times[i] = row.createdAt
	}
	_, err := l.core.Store.WritePool().Exec(ctx, `INSERT INTO query_log
    (collection_id, collection_name, query, top_k, result_count, avg_score, latency_ms, search_mode, created_at)
SELECT c.id, r.collection_name, r.query, r.top_k, r.result_count, r.avg_score, r.latency_ms, r.search_mode, r.created_at
FROM unnest($1::uuid[], $2::text[], $3::text[], $4::int4[], $5::int4[], $6::float8[], $7::float8[], $8::text[],
    $9::timestamptz[]) AS r (collection_id, collection_name, query, top_k, result_count, avg_score, latency_ms,
    search_mode, created_at)
LEFT JOIN collections c ON c.id = r.collection_id`,
		collectionIDs, names, queries, topKs, counts, scores, latencies, modes, times)
	if err != nil {
		slog.Warn("write query log rows", "count", len(batch), "error", err.Error())
	}
}
