package model

import (
	"time"

	"github.com/google/uuid"
)

type MCPServer struct {
	ID         uuid.UUID  `json:"id"`
	Title      string     `json:"title"`
	ServerName string     `json:"server_name"`
	Collection *string    `json:"collection"`
	KeyPrefix  string     `json:"key_prefix"`
	LastUsedAt *time.Time `json:"last_used_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type CreatedMCPServer struct {
	MCPServer
	APIKey string `json:"api_key"`
}

type MCPServerList struct {
	Servers []MCPServer `json:"servers"`
	Total   int         `json:"total"`
}

type CreateMCPServerInput struct {
	Title      string  `json:"title"`
	ServerName string  `json:"server_name"`
	Collection *string `json:"collection,omitzero"`
}

type UpdateMCPServerInput struct {
	Title      *string `json:"title,omitzero"`
	ServerName *string `json:"server_name,omitzero"`
	Collection *string `json:"collection,omitzero"`
}

func mcpserversDeclarations() []declaration {
	return []declaration{
		typeOf(MCPServer{}),
		typeOf(CreatedMCPServer{}),
		typeOf(MCPServerList{}),
		typeOf(CreateMCPServerInput{}),
		typeOf(UpdateMCPServerInput{}),
	}
}
