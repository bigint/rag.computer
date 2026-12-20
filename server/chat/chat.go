package chat

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/bigint/rag.computer/server/core"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/search"
	"github.com/bigint/rag.computer/server/settings"
	"github.com/bigint/rag.computer/server/urlsafe"
	"github.com/bigint/rag.computer/server/vectors"
)

const (
	defaultBaseURL    = "https://api.openai.com/v1"
	modelTimeout      = 60 * time.Second
	heartbeatInterval = 15 * time.Second
)

type Service struct {
	core    *core.Core
	search  *search.Service
	vectors *vectors.Store
}

func New(c *core.Core, s *search.Service, v *vectors.Store) *Service {
	return &Service{core: c, search: s, vectors: v}
}

type Caller struct {
	UserID        *uuid.UUID
	ForcedFilters map[string]any
}

type Turn struct {
	Collection    string
	UserMessage   model.ChatMessage
	Messages      []Message
	Sources       []model.ChatSource
	Timings       model.QueryTimings
	Retrieval     map[string]any
	ModelProvider string
	Model         string
	Temperature   float64
	Credential    Credential
	BaseURL       string
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func (s *Service) policy(ctx context.Context) urlsafe.Policy {
	return urlsafe.Policy{
		Allowlist:    s.core.Settings.Strings(ctx, settings.AllowedChatBaseURLs),
		AllowPrivate: s.core.Settings.Bool(ctx, settings.AllowPrivateChatBaseURLs),
	}
}

func newMessage(role model.ChatRole, content string, retrieval map[string]any, sources []model.ChatSource) model.ChatMessage {
	if retrieval == nil {
		retrieval = map[string]any{}
	}
	if sources == nil {
		sources = []model.ChatSource{}
	}
	return model.ChatMessage{
		ID:        newID(),
		Role:      role,
		Content:   content,
		Status:    model.ChatMessageComplete,
		Retrieval: retrieval,
		Sources:   sources,
		CreatedAt: time.Now().UTC(),
	}
}

func (t *Turn) assistantMessage(content string) model.ChatMessage {
	message := newMessage(model.ChatRoleAssistant, content, t.Retrieval, t.Sources)
	provider, name := t.ModelProvider, t.Model
	message.ModelProvider = &provider
	message.Model = &name
	return message
}

func newID() uuid.UUID {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.New()
	}
	return id
}
