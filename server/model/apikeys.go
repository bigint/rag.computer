package model

import (
	"time"

	"github.com/google/uuid"
)

type APIKey struct {
	ID         uuid.UUID  `json:"id"`
	Name       string     `json:"name"`
	Prefix     string     `json:"prefix"`
	Active     bool       `json:"active"`
	Scopes     []string   `json:"scopes"`
	Collection *string    `json:"collection"`
	Tenant     *string    `json:"tenant"`
	LastUsedAt *time.Time `json:"last_used_at"`
	ExpiresAt  *time.Time `json:"expires_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type CreatedAPIKey struct {
	APIKey
	Key string `json:"key"`
}

type APIKeyList struct {
	Keys       []APIKey `json:"keys"`
	Total      *int     `json:"total"`
	NextCursor *string  `json:"next_cursor"`
}

type CreateAPIKeyInput struct {
	Name       string     `json:"name"`
	ExpiresAt  *time.Time `json:"expires_at,omitzero"`
	Scopes     []string   `json:"scopes,omitzero"`
	Collection *string    `json:"collection,omitzero"`
	Tenant     *string    `json:"tenant,omitzero"`
}

type UpdateAPIKeyInput struct {
	Name       *string    `json:"name,omitzero"`
	Active     *bool      `json:"active,omitzero"`
	ExpiresAt  *time.Time `json:"expires_at,omitzero"`
	Scopes     *[]string  `json:"scopes,omitzero"`
	Collection *string    `json:"collection,omitzero"`
	Tenant     *string    `json:"tenant,omitzero"`
}

func apikeysDeclarations() []declaration {
	return []declaration{
		typeOf(APIKey{}),
		typeOf(CreatedAPIKey{}),
		typeOf(APIKeyList{}),
		typeOf(CreateAPIKeyInput{}),
		typeOf(UpdateAPIKeyInput{}),
	}
}
