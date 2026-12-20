package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/bigint/rag.computer/server/accesslog"
	"github.com/bigint/rag.computer/server/auth"
	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/search"
)

const queryScopeRead = "query:read"

func (s *AppState) queryRoutes() httpapi.Routes {
	return httpapi.Routes{
		{Pattern: "POST /v1/collections/{name}/query", Handler: s.handleCollectionQuery},
		{Pattern: "POST /v1/query", Handler: s.handleMultiQuery},
		{Pattern: "POST /v1/batch/query", Handler: s.handleBatchQuery},
	}
}

func (s *AppState) queryTarget(ctx context.Context, name string) (*catalog.Collection, error) {
	c, err := catalog.ByName(ctx, s.Core.Store.Read(), name)
	if errors.Is(err, catalog.ErrNotFound) {
		return nil, errNoCollection
	}
	return c, err
}

func queryTenantField(c *catalog.Collection) string {
	if c == nil || c.TenantField == nil {
		return ""
	}
	return *c.TenantField
}

func queryTenantAdmission(p *auth.Principal) func(c *catalog.Collection) (map[string]any, error) {
	return func(c *catalog.Collection) (map[string]any, error) {
		if c == nil {
			return nil, nil
		}
		if err := enforceCollectionPin(p, c.Name); err != nil {
			return nil, err
		}
		return tenantFilter(p, queryTenantField(c))
	}
}

func (s *AppState) handleCollectionQuery(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, err := requireScope(r, queryScopeRead)
	if err != nil {
		return err
	}
	name := r.PathValue("name")
	if err := enforceCollectionPin(p, name); err != nil {
		return err
	}
	req, err := httpapi.ReadJSON[model.QueryRequest](r)
	if err != nil {
		return err
	}
	queryNoteCollection(r, accesslog.ActionQueryRun, name, queryRequestMetadata(req.Query, req.Filters, map[string]any{
		"requested_top_k": queryLoggedValue(req.TopK),
		"rerank_override": queryLoggedValue(req.Rerank),
		"skip_cache":      req.SkipCache,
	}))
	c, err := s.queryTarget(ctx, name)
	if err != nil {
		return err
	}
	accesslog.Annotate(ctx, accesslog.Annotation{ResourceID: c.ID.String(), Metadata: queryEffectiveSettings(c, req)})
	forced, err := tenantFilter(p, queryTenantField(c))
	if err != nil {
		return err
	}
	response, err := s.Search.Query(ctx, search.Scope{ForcedFilters: forced}, c, req)
	if err != nil {
		return querySearchFailure(err)
	}
	queryNote(r, queryOutcomeMetadata(response))
	return httpapi.WriteJSON(w, http.StatusOK, response)
}

func (s *AppState) handleMultiQuery(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, err := requireScope(r, queryScopeRead)
	if err != nil {
		return err
	}
	if err := forbidPinned(p); err != nil {
		return err
	}
	req, err := httpapi.ReadJSON[model.MultiQueryRequest](r)
	if err != nil {
		return err
	}
	queryNote(r, queryMultiMetadata(req))
	if len(req.Collections) < 1 || len(req.Collections) > search.MaxCollections {
		return form.Invalid("collections", "Choose between 1 and 20 collections.")
	}
	collections := make([]*catalog.Collection, len(req.Collections))
	for i, name := range req.Collections {
		if collections[i], err = s.queryTarget(ctx, name); err != nil {
			return err
		}
	}
	response, err := s.Search.Multi(ctx, search.Scope{Admit: queryTenantAdmission(p)}, collections, req)
	if err != nil {
		return querySearchFailure(err)
	}
	queryNote(r, map[string]any{"result_count": response.Total, "collections_hit": queryCollectionsHit(response.Results)})
	return httpapi.WriteJSON(w, http.StatusOK, response)
}

func (s *AppState) handleBatchQuery(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, err := requireScope(r, queryScopeRead)
	if err != nil {
		return err
	}
	if err := forbidPinned(p); err != nil {
		return err
	}
	req, err := httpapi.ReadJSON[model.BatchQueryRequest](r)
	if err != nil {
		return err
	}
	queryNote(r, queryBatchMetadata(req))
	response, err := s.Search.Batch(ctx, search.Scope{Admit: queryTenantAdmission(p)}, nil, req)
	if err != nil {
		return querySearchFailure(err)
	}
	queryNote(r, queryBatchOutcome(response))
	return httpapi.WriteJSON(w, http.StatusOK, response)
}
