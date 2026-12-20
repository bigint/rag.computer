package search

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/vectors"
)

const rrfK = 60

type outcome struct {
	hits    []vectors.Hit
	timings model.QueryTimings
}

func milliseconds(d time.Duration) float64 {
	return math.Round(float64(d.Microseconds())/10) / 100
}

func (s *Service) embedQuery(ctx context.Context, p plan) ([]float32, bool, error) {
	identity, err := catalog.EmbeddingFor(ctx, s.core, p.collection)
	if err != nil {
		return nil, false, fmt.Errorf("resolve the embedding model for %s: %w", p.collection.Name, err)
	}
	if identity.Provider == "" || identity.Model == "" {
		return nil, false, httpapi.ErrMessage(http.StatusBadRequest,
			fmt.Sprintf("The collection %s has no embedding model.", p.collection.Name))
	}
	return s.embed.EmbedQuery(ctx, identity, p.query, p.skipCache)
}

func (s *Service) run(ctx context.Context, p plan, started time.Time) (outcome, error) {
	var (
		out  outcome
		hits []vectors.Hit
		err  error
	)
	switch p.mode {
	case model.SearchKeyword:
		searchStart := time.Now()
		hits, err = s.vectors.Keyword(ctx, p.collection, p.query, vectors.SearchOptions{
			TopK: p.topK, Pool: fusionPool(p.topK), Filter: p.filter,
		})
		out.timings.SearchMs = milliseconds(time.Since(searchStart))
	case model.SearchHybrid:
		hits, err = s.hybrid(ctx, p, &out.timings)
	default:
		hits, err = s.semantic(ctx, p, &out.timings)
	}
	if err != nil {
		slog.Warn("search failed", "collection", p.collection.Name, "mode", string(p.mode), "error", err.Error())
		return outcome{}, err
	}
	hits = s.maybeRerank(ctx, p, hits, &out.timings)
	if len(hits) > p.topK {
		hits = hits[:p.topK]
	}
	if p.minScore != nil {
		kept := hits[:0]
		for _, hit := range hits {
			if hit.Score >= *p.minScore {
				kept = append(kept, hit)
			}
		}
		hits = kept
	}
	if hits == nil {
		hits = []vectors.Hit{}
	}
	out.hits = hits
	total := time.Since(started)
	out.timings.TotalMs = milliseconds(total)
	s.log.record(p, hits, out.timings.TotalMs)
	slog.Debug("searched a collection", "collection", p.collection.Name, "mode", string(p.mode),
		"results", len(hits), "total_ms", out.timings.TotalMs)
	return out, nil
}

func (s *Service) semantic(ctx context.Context, p plan, timings *model.QueryTimings) ([]vectors.Hit, error) {
	embedStart := time.Now()
	vector, cached, err := s.embedQuery(ctx, p)
	timings.EmbedMs = milliseconds(time.Since(embedStart))
	timings.CacheHit = cached
	if err != nil {
		return nil, err
	}
	searchStart := time.Now()
	hits, err := s.vectors.Semantic(ctx, p.collection, vector, vectors.SearchOptions{TopK: p.topK, Filter: p.filter})
	timings.SearchMs = milliseconds(time.Since(searchStart))
	return hits, err
}

func (s *Service) hybrid(ctx context.Context, p plan, timings *model.QueryTimings) ([]vectors.Hit, error) {
	embedStart := time.Now()
	vector, cached, err := s.embedQuery(ctx, p)
	timings.EmbedMs = milliseconds(time.Since(embedStart))
	timings.CacheHit = cached
	if err != nil {
		return nil, err
	}
	pool := fusionPool(p.topK)
	searchStart := time.Now()
	var semantic, keyword []vectors.Hit
	group, groupCtx := errgroup.WithContext(ctx)
	group.Go(func() error {
		var err error
		semantic, err = s.vectors.Semantic(groupCtx, p.collection, vector, vectors.SearchOptions{TopK: pool, Filter: p.filter})
		return err
	})
	group.Go(func() error {
		var err error
		keyword, err = s.vectors.Keyword(groupCtx, p.collection, p.query, vectors.SearchOptions{
			TopK: pool, Pool: pool, Filter: p.filter,
		})
		return err
	})
	err = group.Wait()
	timings.SearchMs = milliseconds(time.Since(searchStart))
	if err != nil {
		return nil, err
	}
	fused := Fuse([][]vectors.Hit{semantic, keyword}, rrfK)
	if len(fused) > p.topK {
		fused = fused[:p.topK]
	}
	return fused, nil
}

func Fuse(lists [][]vectors.Hit, k int) []vectors.Hit {
	best := 1.0
	if len(lists) > 0 {
		best = float64(len(lists)) / float64(k+1)
	}
	scores := map[string]float64{}
	items := map[string]vectors.Hit{}
	var order []string
	for _, list := range lists {
		for rank, hit := range list {
			if _, seen := items[hit.ID]; !seen {
				items[hit.ID] = hit
				order = append(order, hit.ID)
			}
			scores[hit.ID] += 1.0 / float64(k+rank+1)
		}
	}
	fused := make([]vectors.Hit, len(order))
	for i, id := range order {
		hit := items[id]
		hit.Score = math.Round(scores[id]/best*1e6) / 1e6
		fused[i] = hit
	}
	sortByScore(fused, func(h vectors.Hit) float64 { return scores[h.ID] })
	return fused
}
