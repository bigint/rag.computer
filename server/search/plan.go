package search

import (
	"unicode/utf8"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/vectors"
)

const (
	MaxTopK         = 200
	MaxQueryChars   = 16000
	MaxCollections  = 20
	MaxBatchQueries = 20
	fallbackTopK    = 10
)

type defaults struct {
	topK     int
	minScore *float64
	mode     model.SearchMode
}

func collectionDefaults(c *catalog.Collection) defaults {
	d := defaults{topK: c.DefaultTopK, minScore: c.DefaultMinScore, mode: model.SearchMode(c.DefaultSearchMode)}
	if d.topK <= 0 || d.topK > MaxTopK {
		d.topK = fallbackTopK
	}
	if !validMode(d.mode) {
		d.mode = model.SearchSemantic
	}
	return d
}

var requestDefaults = defaults{topK: fallbackTopK, mode: model.SearchSemantic}

func validMode(mode model.SearchMode) bool {
	switch mode {
	case model.SearchSemantic, model.SearchKeyword, model.SearchHybrid:
		return true
	}
	return false
}

func validateQuery(req model.QueryRequest, prefix string) error {
	var errs form.FieldErrors
	if utf8.RuneCountInString(req.Query) > MaxQueryChars {
		errs.Add(prefix+"query", "Keep the query under 16,000 characters.")
	}
	if req.TopK != nil && (*req.TopK < 1 || *req.TopK > MaxTopK) {
		errs.Add(prefix+"top_k", "Choose a top_k between 1 and 200.")
	}
	if req.SearchMode != nil && !validMode(*req.SearchMode) {
		errs.Add(prefix+"search_mode", "Choose semantic, keyword or hybrid.")
	}
	return errs.Err()
}

type plan struct {
	collection *catalog.Collection
	query      string
	topK       int
	minScore   *float64
	mode       model.SearchMode
	filter     *vectors.Filter
	rerank     *bool
	multimodal bool
	skipCache  bool
}

func newPlan(c *catalog.Collection, req model.QueryRequest, filters map[string]any, d defaults) (plan, error) {
	filter, err := vectors.ParseFilter(filters)
	if err != nil {
		return plan{}, err
	}
	p := plan{
		collection: c,
		query:      req.Query,
		topK:       d.topK,
		minScore:   d.minScore,
		mode:       d.mode,
		filter:     filter,
		rerank:     req.Rerank,
		multimodal: req.Multimodal && c.MultimodalEnabled,
		skipCache:  req.SkipCache,
	}
	if req.TopK != nil {
		p.topK = *req.TopK
	}
	if req.MinScore != nil {
		p.minScore = req.MinScore
	}
	if req.SearchMode != nil {
		p.mode = *req.SearchMode
	}
	return p, nil
}

func fusionPool(topK int) int {
	return min(topK*5, MaxTopK)
}
