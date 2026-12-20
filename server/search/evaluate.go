package search

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/model"
)

const (
	MaxEvaluationCases = 500
	MaxEvaluationTopK  = 100
	defaultEvalTopK    = 10
)

func validateEvaluation(req model.EvaluationRequest) error {
	var errs form.FieldErrors
	if len(req.Cases) < 1 || len(req.Cases) > MaxEvaluationCases {
		errs.Add("cases", "Send between 1 and 500 cases.")
	}
	if req.TopK < 0 || req.TopK > MaxEvaluationTopK {
		errs.Add("top_k", "Choose a top_k between 1 and 100.")
	}
	if req.SearchMode != nil && !validMode(*req.SearchMode) {
		errs.Add("search_mode", "Choose semantic, keyword or hybrid.")
	}
	for i, c := range req.Cases {
		prefix := fmt.Sprintf("cases.%d.", i)
		if strings.TrimSpace(c.Query) == "" {
			errs.Add(prefix+"query", "Enter a query.")
		}
		if len(c.RelevantIDs) == 0 {
			errs.Add(prefix+"relevant_ids", "List at least one relevant id.")
		}
		if c.TopK != nil && (*c.TopK < 1 || *c.TopK > MaxEvaluationTopK) {
			errs.Add(prefix+"top_k", "Choose a top_k between 1 and 100.")
		}
	}
	return errs.Err()
}

func (s *Service) Evaluate(ctx context.Context, sc Scope, c *catalog.Collection, req model.EvaluationRequest) (model.EvaluationResponse, error) {
	if err := validateEvaluation(req); err != nil {
		return model.EvaluationResponse{}, err
	}
	topK := req.TopK
	if topK == 0 {
		topK = defaultEvalTopK
	}
	mode := model.SearchSemantic
	if req.SearchMode != nil {
		mode = *req.SearchMode
	}
	response := model.EvaluationResponse{Collection: c.Name, TotalCases: len(req.Cases), PerCase: []model.EvaluationCaseResult{}}
	var recallSum, rrSum, ndcgSum float64
	for _, evalCase := range req.Cases {
		requested := evalCase.Filters
		if len(requested) == 0 {
			requested = req.Filters
		}
		filters, err := sc.filtersFor(c, requested)
		if err != nil {
			return model.EvaluationResponse{}, err
		}
		caseTopK := topK
		if evalCase.TopK != nil {
			caseTopK = *evalCase.TopK
		}
		p, err := newPlan(c, model.QueryRequest{Query: evalCase.Query}, filters, defaults{topK: caseTopK, mode: mode})
		if err != nil {
			return model.EvaluationResponse{}, err
		}
		out, err := s.run(ctx, p, time.Now())
		if err != nil {
			return model.EvaluationResponse{}, err
		}
		hitIDs := make([]string, len(out.hits))
		for i, hit := range out.hits {
			hitIDs[i] = hit.ID
			if hit.DocumentID != nil && *hit.DocumentID != "" {
				hitIDs[i] = *hit.DocumentID
			}
		}
		recall := Recall(hitIDs, evalCase.RelevantIDs)
		rr := ReciprocalRank(hitIDs, evalCase.RelevantIDs)
		ndcg := NDCG(hitIDs, evalCase.RelevantIDs)
		recallSum += recall
		rrSum += rr
		ndcgSum += ndcg
		response.PerCase = append(response.PerCase, model.EvaluationCaseResult{
			Query:          evalCase.Query,
			HitIDs:         hitIDs,
			ExpectedIDs:    evalCase.RelevantIDs,
			RecallAtK:      round4(recall),
			ReciprocalRank: round4(rr),
			NDCGAtK:        round4(ndcg),
		})
	}
	n := float64(len(req.Cases))
	response.RecallAtKAvg = round4(recallSum / n)
	response.MRR = round4(rrSum / n)
	response.NDCGAtKAvg = round4(ndcgSum / n)
	return response, nil
}

func round4(x float64) float64 {
	return math.Round(x*1e4) / 1e4
}

func setOf(ids []string) map[string]struct{} {
	set := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		set[id] = struct{}{}
	}
	return set
}

func Recall(hitIDs, expected []string) float64 {
	want := setOf(expected)
	if len(want) == 0 {
		return 0
	}
	found := 0
	for id := range setOf(hitIDs) {
		if _, ok := want[id]; ok {
			found++
		}
	}
	return float64(found) / float64(len(want))
}

func ReciprocalRank(hitIDs, expected []string) float64 {
	want := setOf(expected)
	for i, id := range hitIDs {
		if _, ok := want[id]; ok {
			return 1 / float64(i+1)
		}
	}
	return 0
}

func NDCG(hitIDs, expected []string) float64 {
	want := setOf(expected)
	if len(want) == 0 {
		return 0
	}
	dcg := 0.0
	for i, id := range hitIDs {
		if _, ok := want[id]; ok {
			dcg += 1 / math.Log2(float64(i+2))
		}
	}
	ideal := 0.0
	for i := 1; i <= min(len(want), len(hitIDs)); i++ {
		ideal += 1 / math.Log2(float64(i+1))
	}
	if ideal == 0 {
		return 0
	}
	return dcg / ideal
}
