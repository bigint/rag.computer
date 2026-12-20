package api

import (
	"net/http"

	"github.com/bigint/rag.computer/server/accesslog"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/search"
)

const queryEvaluationBodyLimit = 8 << 20

var queryErrEvaluationPinned = httpapi.ErrMessage(http.StatusForbidden, "This API key can't use that collection.")

func (s *AppState) evaluationRoutes() httpapi.Routes {
	return httpapi.Routes{
		{Pattern: "POST /v1/evaluation", Handler: s.handleEvaluation},
	}
}

func (s *AppState) handleEvaluation(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, err := requireScope(r, queryScopeRead)
	if err != nil {
		return err
	}
	req, err := httpapi.ReadJSONLimit[model.EvaluationRequest](r, queryEvaluationBodyLimit)
	if err != nil {
		return err
	}
	queryNoteCollection(r, accesslog.ActionEvaluationRun, req.Collection, queryEvaluationMetadata(req))
	if p.Pinned() && p.Collection != req.Collection {
		return queryErrEvaluationPinned
	}
	c, err := s.queryTarget(ctx, req.Collection)
	if err != nil {
		return err
	}
	forced, err := tenantFilter(p, queryTenantField(c))
	if err != nil {
		return err
	}
	response, err := s.Search.Evaluate(ctx, search.Scope{ForcedFilters: forced}, c, req)
	if err != nil {
		return querySearchFailure(err)
	}
	queryNote(r, map[string]any{
		"recall_at_k_avg": response.RecallAtKAvg,
		"mrr":             response.MRR,
		"ndcg_at_k_avg":   response.NDCGAtKAvg,
	})
	return httpapi.WriteJSON(w, http.StatusOK, response)
}
