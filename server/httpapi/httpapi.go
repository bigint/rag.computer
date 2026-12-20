package httpapi

import (
	"net/http"
	"strings"
)

type Handler func(w http.ResponseWriter, r *http.Request) error

func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := h(w, r); err != nil {
		WriteError(w, r, err)
	}
}

func Wrap(h http.Handler) Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		h.ServeHTTP(w, r)
		return nil
	}
}

type Route struct {
	Pattern string
	Handler Handler
}

type Routes []Route

type Mux struct {
	notFound    http.HandlerFunc
	wrongMethod http.HandlerFunc

	mux   *http.ServeMux
	paths map[string][]string
}

func NewMux(notFound, wrongMethod http.HandlerFunc) *Mux {
	m := &Mux{notFound: notFound, wrongMethod: wrongMethod, mux: http.NewServeMux(), paths: map[string][]string{}}
	m.mux.HandleFunc("/", m.unmatched)
	return m
}

func (m *Mux) Add(routes Routes) {
	for _, route := range routes {
		m.mux.Handle(route.Pattern, route.Handler)
		_, path, ok := strings.Cut(route.Pattern, " ")
		if !ok {
			continue
		}
		if _, seen := m.paths[path]; !seen {
			m.paths[path] = strings.Split(strings.Trim(path, "/"), "/")
		}
	}
}

func (m *Mux) unmatched(w http.ResponseWriter, r *http.Request) {
	given := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	for _, segments := range m.paths {
		if segmentsMatch(segments, given) {
			m.wrongMethod(w, r)
			return
		}
	}
	m.notFound(w, r)
}

func segmentsMatch(pattern, given []string) bool {
	for i, segment := range pattern {
		if strings.HasPrefix(segment, "{") && strings.HasSuffix(segment, "...}") {
			return true
		}
		if i >= len(given) {
			return false
		}
		if strings.HasPrefix(segment, "{") && strings.HasSuffix(segment, "}") {
			if given[i] == "" {
				return false
			}
			continue
		}
		if segment != given[i] {
			return false
		}
	}
	return len(pattern) == len(given)
}

func (m *Mux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.mux.ServeHTTP(w, r)
}

func IsAPIPath(path string) bool {
	switch {
	case path == "/v1", strings.HasPrefix(path, "/v1/"):
		return true
	case strings.HasPrefix(path, "/health"):
		return true
	case path == "/mcp", strings.HasPrefix(path, "/mcp/"):
		return true
	case path == "/live", path == "/up":
		return true
	}
	return false
}

func Unrouted(fallback http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if IsAPIPath(r.URL.Path) || fallback == nil {
			ErrRouteNotFound.Respond(w)
			return
		}
		fallback.ServeHTTP(w, r)
	}
}

func WrongMethod(w http.ResponseWriter, r *http.Request) {
	ErrWrongMethod.Respond(w)
}
