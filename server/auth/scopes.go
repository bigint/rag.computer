package auth

import (
	"fmt"
	"slices"
	"strings"
)

var ScopeResources = []string{"*", "collection", "document", "query", "chat", "webhook", "api_key", "user", "audit", "vector"}

var ScopeActions = []string{"*", "read", "write", "upload", "delete", "admin"}

var DefaultScopes = []string{"*:*"}

func ScopeMatches(granted string, required string) bool {
	grantedResource, grantedAction, ok := strings.Cut(granted, ":")
	if !ok || grantedResource == "" || grantedAction == "" {
		return false
	}
	requiredResource, requiredAction, _ := strings.Cut(required, ":")
	if grantedResource != "*" && grantedResource != requiredResource {
		return false
	}
	return grantedAction == "*" || grantedAction == requiredAction
}

func HasScope(granted []string, required string) bool {
	if len(granted) == 0 {
		return true
	}
	return slices.ContainsFunc(granted, func(scope string) bool { return ScopeMatches(scope, required) })
}

func ScopeProblem(scope string) string {
	parts := strings.Split(scope, ":")
	if len(parts) != 2 {
		return fmt.Sprintf("must each be resource:action, and %q isn't", scope)
	}
	if !slices.Contains(ScopeResources, parts[0]) {
		return fmt.Sprintf("can't name the resource %q (use one of %s)", parts[0], strings.Join(ScopeResources, ", "))
	}
	if !slices.Contains(ScopeActions, parts[1]) {
		return fmt.Sprintf("can't name the action %q (use one of %s)", parts[1], strings.Join(ScopeActions, ", "))
	}
	return ""
}
