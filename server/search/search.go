package search

import (
	"context"
	"net/http"
	"time"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/core"
	"github.com/bigint/rag.computer/server/embed"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/vectors"
)

type Scope struct {
	ForcedFilters map[string]any
	Actor         *string
	Admit         func(c *catalog.Collection) (map[string]any, error)
}

func (sc Scope) filtersFor(c *catalog.Collection, requested map[string]any) (map[string]any, error) {
	forced := sc.ForcedFilters
	if sc.Admit != nil {
		admitted, err := sc.Admit(c)
		if err != nil {
			return nil, err
		}
		forced = admitted
	}
	return MergeFilters(requested, forced), nil
}

func MergeFilters(requested, forced map[string]any) map[string]any {
	if len(forced) == 0 {
		return requested
	}
	merged := make(map[string]any, len(requested)+len(forced))
	for field, value := range requested {
		merged[field] = value
	}
	for field, value := range forced {
		merged[field] = value
	}
	return merged
}

type queryEmbedder interface {
	EmbedQuery(ctx context.Context, id catalog.Embedding, text string, skipCache bool) ([]float32, bool, error)
}

type Service struct {
	core      *core.Core
	embed     queryEmbedder
	vectors   *vectors.Store
	client    *http.Client
	rerankURL string
	rerankers chan struct{}
	log       *queryLog
}

func New(c *core.Core, e *embed.Service, v *vectors.Store) *Service {
	return &Service{
		core:      c,
		embed:     e,
		vectors:   v,
		client:    &http.Client{Timeout: rerankTimeout},
		rerankURL: cohereRerankURL,
		rerankers: make(chan struct{}, rerankConcurrency),
		log:       newQueryLog(c),
	}
}

func (s *Service) Query(ctx context.Context, sc Scope, c *catalog.Collection, req model.QueryRequest) (model.QueryResponse, error) {
	started := time.Now()
	if err := validateQuery(req, ""); err != nil {
		return model.QueryResponse{}, err
	}
	filters, err := sc.filtersFor(c, req.Filters)
	if err != nil {
		return model.QueryResponse{}, err
	}
	p, err := newPlan(c, req, filters, collectionDefaults(c))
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
	timings := out.timings
	return model.QueryResponse{
		Results:    results,
		Query:      req.Query,
		Collection: c.Name,
		Total:      len(results),
		Timings:    &timings,
	}, nil
}
