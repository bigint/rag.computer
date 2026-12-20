package model

import (
	"time"

	"github.com/google/uuid"
)

type AuditLogEntry struct {
	ID           uuid.UUID      `json:"id"`
	ActorID      *uuid.UUID     `json:"actor_id"`
	ActorEmail   *string        `json:"actor_email"`
	APIKeyID     *uuid.UUID     `json:"api_key_id"`
	Action       string         `json:"action"`
	ResourceType string         `json:"resource_type"`
	ResourceID   *string        `json:"resource_id"`
	Metadata     map[string]any `json:"metadata"`
	IP           *string        `json:"ip"`
	UserAgent    *string        `json:"user_agent"`
	CreatedAt    time.Time      `json:"created_at"`
}

type AuditLogList struct {
	Entries    []AuditLogEntry `json:"entries"`
	Total      *int            `json:"total"`
	NextCursor *string         `json:"next_cursor"`
}

func auditDeclarations() []declaration {
	return []declaration{
		typeOf(AuditLogEntry{}),
		typeOf(AuditLogList{}),
	}
}
