package api

import (
	"net/http"
	"slices"
	"strings"

	"github.com/bigint/rag.computer/server/audit"
	"github.com/bigint/rag.computer/server/auth"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/settings"
)

var publicRoutes = [...][2]string{
	{http.MethodGet, "/v1/auth/setup-status"},
	{http.MethodPost, "/v1/auth/setup"},
	{http.MethodPost, "/v1/auth/login"},
}

var (
	errMissingOrigin = httpapi.ErrCode(http.StatusForbidden, "csrf",
		"Signed-in changes need an Origin header from this bigRAG's address.")
	errWrongOrigin = httpapi.ErrCode(http.StatusForbidden, "csrf",
		"Changes from that origin aren't allowed here.")
)

func isPublic(method string, path string) bool {
	for _, public := range publicRoutes {
		if public[0] == method && public[1] == path {
			return true
		}
	}
	return false
}

func isGated(path string) bool {
	return path == "/v1" || strings.HasPrefix(path, "/v1/") || path == "/mcp" || strings.HasPrefix(path, "/mcp/")
}

func isMutating(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	}
	return false
}

func (s *AppState) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isGated(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		ctx := r.Context()
		ip := audit.ResolveClientIP(r, s.Core.Settings.Strings(ctx, settings.TrustedProxies))
		r = r.WithContext(audit.WithClientIP(ctx, ip))
		if err := s.checkOrigin(r); err != nil {
			httpapi.WriteError(w, r, err)
			return
		}
		p, err := s.principalOf(r)
		switch {
		case err != nil:
			httpapi.WriteError(w, r, err)
			return
		case p != nil:
			r = r.WithContext(auth.With(r.Context(), p))
		case isPublic(r.Method, r.URL.Path):
		default:
			errSignInFirst.Respond(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *AppState) principalOf(r *http.Request) (*auth.Principal, error) {
	if token, ok := auth.BearerToken(r); ok {
		return auth.ResumeAPIKey(r.Context(), s.Core.Store, token)
	}
	if token, ok := auth.SessionToken(r); ok {
		return auth.ResumeSession(r.Context(), s.Core.Store, token)
	}
	return nil, nil
}

func (s *AppState) checkOrigin(r *http.Request) error {
	if !isMutating(r.Method) {
		return nil
	}
	if _, bearer := auth.BearerToken(r); bearer {
		return nil
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		if _, cookie := auth.SessionToken(r); cookie {
			return errMissingOrigin
		}
		return nil
	}
	if s.allowsOrigin(r, origin) {
		return nil
	}
	return errWrongOrigin
}

func (s *AppState) allowsOrigin(r *http.Request, origin string) bool {
	origin = strings.TrimRight(origin, "/")
	if strings.EqualFold(origin, s.Core.Config.Origin()) {
		return true
	}
	allowed := s.Core.Settings.Strings(r.Context(), settings.CORSOrigins)
	return slices.ContainsFunc(allowed, func(entry string) bool {
		entry = strings.TrimRight(strings.TrimSpace(entry), "/")
		return entry != "*" && strings.EqualFold(entry, origin)
	})
}

func (s *AppState) LiveAuthenticate(r *http.Request) (bool, error) {
	token, ok := auth.SessionToken(r)
	if !ok {
		return false, nil
	}
	p, err := auth.ResumeSession(r.Context(), s.Core.Store, token)
	if err != nil {
		return false, err
	}
	return p != nil, nil
}
