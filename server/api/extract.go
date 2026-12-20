package api

import (
	"fmt"
	"maps"
	"net/http"

	"github.com/bigint/rag.computer/server/auth"
	"github.com/bigint/rag.computer/server/httpapi"
)

var (
	errSignInFirst  = httpapi.ErrCode(http.StatusUnauthorized, "unauthorized", "Sign in first.")
	errAdminsOnly   = httpapi.ErrMessage(http.StatusForbidden, "Only admins can do that.")
	errSessionOnly  = httpapi.ErrMessage(http.StatusForbidden, "Sign in with your account to do that; API keys can't.")
	errNoCollection = httpapi.ErrNotFound("collection")
	errPinnedKey    = httpapi.ErrMessage(http.StatusForbidden,
		"This API key is pinned to one collection, so it can't do that.")
	errNoTenant = httpapi.ErrMessage(http.StatusBadRequest,
		"This collection is split by tenant, and this API key isn't scoped to a tenant.")
)

func signedIn(r *http.Request) (*auth.Principal, error) {
	p := auth.From(r.Context())
	if p == nil {
		return nil, errSignInFirst
	}
	return p, nil
}

func sessionOnly(r *http.Request) (*auth.Principal, error) {
	p, err := signedIn(r)
	if err != nil {
		return nil, err
	}
	if p.Method != auth.MethodSession {
		return nil, errSessionOnly
	}
	return p, nil
}

func admin(r *http.Request) (*auth.Principal, error) {
	p, err := signedIn(r)
	if err != nil {
		return nil, err
	}
	if !p.Admin() {
		return nil, errAdminsOnly
	}
	return p, nil
}

func requireScope(r *http.Request, scope string) (*auth.Principal, error) {
	p, err := signedIn(r)
	if err != nil {
		return nil, err
	}
	if !p.Allows(scope) {
		return nil, httpapi.ErrCode(http.StatusForbidden, "missing_scope",
			fmt.Sprintf("This API key doesn't have the %s scope.", scope))
	}
	return p, nil
}

func enforceCollectionPin(p *auth.Principal, name string) error {
	if p.Pinned() && p.Collection != name {
		return errNoCollection
	}
	return nil
}

func forbidPinned(p *auth.Principal) error {
	if p.Pinned() {
		return errPinnedKey
	}
	return nil
}

func tenantFilter(p *auth.Principal, tenantField string) (map[string]any, error) {
	if tenantField == "" {
		return nil, nil
	}
	if p.Tenant != "" {
		return map[string]any{tenantField: map[string]any{"$eq": p.Tenant}}, nil
	}
	if p.Admin() {
		return nil, nil
	}
	return nil, errNoTenant
}

func tenantMetadata(p *auth.Principal, tenantField string, metadata map[string]any) (map[string]any, error) {
	if tenantField == "" {
		return metadata, nil
	}
	if p.Tenant != "" {
		forced := maps.Clone(metadata)
		if forced == nil {
			forced = map[string]any{}
		}
		forced[tenantField] = p.Tenant
		return forced, nil
	}
	if !p.Admin() {
		return nil, errNoTenant
	}
	if value, ok := metadata[tenantField]; !ok || value == nil || value == "" {
		return nil, httpapi.ErrMessage(http.StatusBadRequest,
			fmt.Sprintf("Set metadata.%s: this collection is split by tenant on that field.", tenantField))
	}
	return metadata, nil
}

func tenantAllows(p *auth.Principal, tenantField string, metadata map[string]any) bool {
	if tenantField == "" || p.Admin() {
		return true
	}
	if p.Tenant == "" {
		return false
	}
	value, ok := metadata[tenantField].(string)
	return ok && value == p.Tenant
}
