package search

import (
	"context"
	"errors"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/vectors"
)

const (
	fanOut       = 8
	multiTimeout = 120 * time.Second
)

type taggedHit struct {
	hit   vectors.Hit
	group int
}

func (s *Service) Multi(ctx context.Context, sc Scope, cs []*catalog.Collection, req model.MultiQueryRequest) (model.MultiQueryResponse, error) {
	if err := validateQuery(req.QueryRequest, ""); err != nil {
		return model.MultiQueryResponse{}, err
	}
	if len(cs) < 1 || len(cs) > MaxCollections {
		return model.MultiQueryResponse{}, form.Invalid("collections", "Choose between 1 and 20 collections.")
	}
	plans := make([]plan, len(cs))
	for i, c := range cs {
		filters, err := sc.filtersFor(c, req.Filters)
		if err != nil {
			return model.MultiQueryResponse{}, err
		}
		if plans[i], err = newPlan(c, req.QueryRequest, filters, requestDefaults); err != nil {
			return model.MultiQueryResponse{}, err
		}
	}
	ctx, cancel := context.WithTimeout(ctx, multiTimeout)
	defer cancel()
	outcomes := make([]outcome, len(plans))
	group, groupCtx := errgroup.WithContext(ctx)
	group.SetLimit(fanOut)
	for i, p := range plans {
		group.Go(func() error {
			out, err := s.run(groupCtx, p, time.Now())
			outcomes[i] = out
			return err
		})
	}
	if err := group.Wait(); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return model.MultiQueryResponse{}, httpapi.ErrUnavailable("Searching those collections took too long.")
		}
		return model.MultiQueryResponse{}, err
	}
	var merged []taggedHit
	for i, out := range outcomes {
		for _, hit := range out.hits {
			merged = append(merged, taggedHit{hit: hit, group: i})
		}
	}
	sortByScore(merged, func(t taggedHit) float64 { return t.hit.Score })
	topK := plans[0].topK
	if len(merged) > topK {
		merged = merged[:topK]
	}
	groups := make([]shapedHits, 0, len(merged))
	for _, tagged := range merged {
		p := plans[tagged.group]
		groups = append(groups, shapedHits{collection: p.collection, hits: []vectors.Hit{tagged.hit}, multimodal: p.multimodal})
	}
	results, err := s.shape(ctx, groups, true)
	if err != nil {
		return model.MultiQueryResponse{}, err
	}
	names := make([]string, len(cs))
	for i, c := range cs {
		names[i] = c.Name
	}
	return model.MultiQueryResponse{Results: results, Query: req.Query, Collections: names, Total: len(results)}, nil
}

func (s *Service) Batch(ctx context.Context, sc Scope, c *catalog.Collection, req model.BatchQueryRequest) (model.BatchQueryResponse, error) {
	if len(req.Queries) < 1 || len(req.Queries) > MaxBatchQueries {
		return model.BatchQueryResponse{}, form.Invalid("queries", "Send between 1 and 20 queries.")
	}
	for i, item := range req.Queries {
		if err := validateQuery(item.QueryRequest, fmt.Sprintf("queries.%d.", i)); err != nil {
			return model.BatchQueryResponse{}, err
		}
	}
	results := make([]model.QueryResponse, len(req.Queries))
	group, groupCtx := errgroup.WithContext(ctx)
	group.SetLimit(fanOut)
	for i, item := range req.Queries {
		group.Go(func() error {
			response, err := s.batchItem(groupCtx, sc, c, item)
			results[i] = response
			return err
		})
	}
	if err := group.Wait(); err != nil {
		return model.BatchQueryResponse{}, err
	}
	return model.BatchQueryResponse{Results: results}, nil
}

func (s *Service) batchItem(ctx context.Context, sc Scope, fallback *catalog.Collection, item model.BatchQueryItem) (model.QueryResponse, error) {
	started := time.Now()
	c := fallback
	if c == nil || (item.Collection != "" && item.Collection != c.Name) {
		found, err := catalog.ByName(ctx, s.core.Store.Read(), item.Collection)
		if errors.Is(err, catalog.ErrNotFound) {
			return model.QueryResponse{}, httpapi.ErrNotFound("collection")
		}
		if err != nil {
			return model.QueryResponse{}, err
		}
		c = found
	}
	filters, err := sc.filtersFor(c, item.Filters)
	if err != nil {
		return model.QueryResponse{}, err
	}
	p, err := newPlan(c, item.QueryRequest, filters, requestDefaults)
	if err != nil {
		return model.QueryResponse{}, err
	}
	out, err := s.run(ctx, p, started)
	if err != nil {
		return model.QueryResponse{}, err
	}
	results, err := s.shape(ctx, []shapedHits{{collection: c, hits: out.hits, multimodal: p.multimodal}}, false)
	if err != nil {
		return model.QueryResponse{}, err
	}
	return model.QueryResponse{Results: results, Query: item.Query, Collection: c.Name, Total: len(results)}, nil
}
