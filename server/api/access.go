package api

import (
	"net/http"
	"regexp"

	"github.com/bigint/rag.computer/server/accesslog"
	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
)

const (
	accessLogDefaultLimit = 100
	accessLogMaxLimit     = 1000
	accessWindowDefault   = 7
	accessWindowMax       = 90
)

var statusFamilyPattern = regexp.MustCompile(`^[1-5]xx$`)

func (s *AppState) accessRoutes() httpapi.Routes {
	return httpapi.Routes{
		{Pattern: "GET /v1/admin/access/logs", Handler: s.handleAccessLogs},
		{Pattern: "GET /v1/admin/access/overview", Handler: s.handleAccessOverview},
	}
}

func (s *AppState) handleAccessLogs(w http.ResponseWriter, r *http.Request) error {
	if _, err := admin(r); err != nil {
		return err
	}
	page, err := httpapi.ReadPage(r, accessLogDefaultLimit, accessLogMaxLimit)
	if err != nil {
		return err
	}
	query := r.URL.Query()
	var invalid form.FieldErrors
	filter := accesslog.Filter{
		Action:     query.Get("action"),
		Collection: query.Get("collection"),
		Method:     query.Get("method"),
		Path:       query.Get("path"),
	}
	limitLength(&invalid, "action", filter.Action, 100)
	limitLength(&invalid, "collection", filter.Collection, 120)
	limitLength(&invalid, "method", filter.Method, 10)
	limitLength(&invalid, "path", filter.Path, 300)
	if family := query.Get("status_family"); family != "" {
		if !statusFamilyPattern.MatchString(family) {
			invalid.Add("status_family", "must look like 2xx, from 1xx to 5xx")
		} else {
			filter.StatusFamily = int(family[0] - '0')
		}
	}
	if query.Get("success") != "" {
		success, ok := httpapi.QueryBool(query, "success", false)
		if !ok {
			invalid.Add("success", "must be true or false")
		}
		filter.Success = &success
	}
	if err := invalid.Err(); err != nil {
		return err
	}
	if filter.ActorID, err = queryActorID(r); err != nil {
		return err
	}
	list, err := accesslog.List(r.Context(), s.Core.Store.Read(), filter, page)
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, list)
}

func (s *AppState) handleAccessOverview(w http.ResponseWriter, r *http.Request) error {
	if _, err := admin(r); err != nil {
		return err
	}
	days, ok := httpapi.QueryInt(r.URL.Query(), "window_days", accessWindowDefault)
	if !ok || days < 1 || days > accessWindowMax {
		return form.Invalid("window_days", "must be a whole number from 1 to 90")
	}
	overview, err := accesslog.Overview(r.Context(), s.Core.Store.Read(), days)
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, overview)
}

func limitLength(invalid *form.FieldErrors, field string, value string, limit int) {
	if len([]rune(value)) > limit {
		invalid.Add(field, "is too long")
	}
}
