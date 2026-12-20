package auth

import (
	"context"

	"github.com/google/uuid"
)

type Principal struct {
	UserID      *uuid.UUID
	Email       string
	DisplayName string
	Role        Role
	Method      Method
	SessionID   *uuid.UUID
	APIKeyID    *uuid.UUID
	APIKeyName  string
	Scopes      []string
	Collection  string
	Tenant      string
	MCP         bool
}

func (p *Principal) Admin() bool {
	return p != nil && p.Method == MethodSession && p.Role == RoleAdmin
}

func (p *Principal) Allows(scope string) bool {
	if p == nil {
		return false
	}
	if p.Method != MethodAPIKey {
		return true
	}
	return HasScope(p.Scopes, scope)
}

func (p *Principal) Pinned() bool {
	return p != nil && p.Collection != ""
}

type principalKey struct{}

func From(ctx context.Context) *Principal {
	p, _ := ctx.Value(principalKey{}).(*Principal)
	return p
}

func With(ctx context.Context, p *Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}
