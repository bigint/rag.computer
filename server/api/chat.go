package api

import (
	"errors"
	"maps"
	"net/http"
	"strings"

	"github.com/bigint/rag.computer/server/accesslog"
	"github.com/bigint/rag.computer/server/auth"
	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/chat"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/hub"
	"github.com/bigint/rag.computer/server/model"
)

const (
	chatScopeRead  = "chat:read"
	chatScopeWrite = "chat:write"
)

func (s *AppState) chatRoutes() httpapi.Routes {
	return httpapi.Routes{
		{Pattern: "GET /v1/chat/question-suggestions", Handler: s.handleChatSuggestions},
		{Pattern: "POST /v1/chat/question-suggestions", Handler: s.handleGenerateChatSuggestions},
		{Pattern: "POST /v1/chat", Handler: s.handleChat},
	}
}

func (s *AppState) chatCollection(r *http.Request, p *auth.Principal, name string) (*catalog.Collection, error) {
	if err := enforceCollectionPin(p, name); err != nil {
		return nil, err
	}
	c, err := catalog.ByName(r.Context(), s.Core.Store.Read(), name)
	if errors.Is(err, catalog.ErrNotFound) {
		return nil, errNoCollection
	}
	return c, err
}

func (s *AppState) handleChatSuggestions(w http.ResponseWriter, r *http.Request) error {
	p, err := requireScope(r, chatScopeRead)
	if err != nil {
		return err
	}
	name := r.URL.Query().Get("collection")
	if err := chat.ValidateCollectionName(name); err != nil {
		return err
	}
	accesslog.Annotate(r.Context(), accesslog.Annotation{
		Action:         "chat.question_suggestions.read",
		ResourceType:   "collection",
		CollectionName: name,
	})
	c, err := s.chatCollection(r, p, strings.TrimSpace(name))
	if err != nil {
		return err
	}
	out, err := s.Chat.Suggestions(r.Context(), c)
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, out)
}

func (s *AppState) handleGenerateChatSuggestions(w http.ResponseWriter, r *http.Request) error {
	p, err := requireScope(r, chatScopeWrite)
	if err != nil {
		return err
	}
	input, err := httpapi.ReadJSON[model.ChatQuestionSuggestionsRequest](r)
	if err != nil {
		return err
	}
	if err := chat.ValidateSuggestionsRequest(input); err != nil {
		return err
	}
	accesslog.Annotate(r.Context(), accesslog.Annotation{
		Action:         "chat.question_suggestions.generate",
		ResourceType:   "collection",
		CollectionName: input.Collection,
		Metadata:       map[string]any{"model": chatValue(input.Model)},
	})
	c, err := s.chatCollection(r, p, strings.TrimSpace(input.Collection))
	if err != nil {
		return err
	}
	out, err := s.Chat.GenerateSuggestions(r.Context(), p.UserID, c, input)
	if err != nil {
		return err
	}
	s.Core.Live.Changed(hub.TopicCollection(c.ID))
	return httpapi.WriteJSON(w, http.StatusOK, out)
}

func (s *AppState) handleChat(w http.ResponseWriter, r *http.Request) error {
	p, err := requireScope(r, chatScopeWrite)
	if err != nil {
		return err
	}
	input, err := httpapi.ReadJSONLimit[model.ChatCreateRequest](r, chat.MaxRequestBytes)
	if err != nil {
		return err
	}
	if err := chat.ValidateRequest(input); err != nil {
		return err
	}
	chatAnnotate(r, input)
	c, err := s.chatCollection(r, p, input.Collection)
	if err != nil {
		return err
	}
	tenantField := ""
	if c.TenantField != nil {
		tenantField = *c.TenantField
	}
	forced, err := tenantFilter(p, tenantField)
	if err != nil {
		return err
	}
	caller := chat.Caller{UserID: p.UserID, ForcedFilters: forced}
	if input.Stream == nil || *input.Stream {
		s.Chat.Stream(w, r, caller, c, input)
		return nil
	}
	out, err := s.Chat.Complete(r.Context(), caller, c, input)
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, out)
}

func chatAnnotate(r *http.Request, input model.ChatCreateRequest) {
	metadata := accesslog.QueryFingerprint(input.Message)
	maps.Copy(metadata, accesslog.FilterSummary(input.Filters))
	metadata["stream"] = input.Stream == nil || *input.Stream
	metadata["requested_top_k"] = chatValue(input.TopK)
	metadata["search_mode"] = chatValue(input.SearchMode)
	metadata["model"] = chatValue(input.Model)
	accesslog.Annotate(r.Context(), accesslog.Annotation{
		Action:         accesslog.ActionChatGenerate,
		ResourceType:   "chat",
		CollectionName: input.Collection,
		Metadata:       metadata,
	})
}

func chatValue[T any](v *T) any {
	if v == nil {
		return nil
	}
	return *v
}
