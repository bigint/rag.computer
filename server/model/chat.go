package model

import (
	"time"

	"github.com/google/uuid"
)

type ChatRole string

const (
	ChatRoleUser      ChatRole = "user"
	ChatRoleAssistant ChatRole = "assistant"
	ChatRoleSystem    ChatRole = "system"
)

type ChatProvider string

const (
	ChatProviderOpenAI           ChatProvider = "openai"
	ChatProviderOpenAICompatible ChatProvider = "openai_compatible"
)

type ChatMessageStatus string

const (
	ChatMessageComplete ChatMessageStatus = "complete"
	ChatMessageError    ChatMessageStatus = "error"
)

type ChatCreateRequest struct {
	Message         string         `json:"message"`
	Collection      string         `json:"collection"`
	Stream          *bool          `json:"stream,omitempty"`
	ModelProvider   *ChatProvider  `json:"model_provider,omitempty"`
	Model           *string        `json:"model,omitempty"`
	Temperature     *float64       `json:"temperature,omitempty"`
	TopK            *int           `json:"top_k,omitempty"`
	SearchMode      *SearchMode    `json:"search_mode,omitempty"`
	MinScore        *float64       `json:"min_score,omitempty"`
	Rerank          *bool          `json:"rerank,omitempty"`
	Filters         map[string]any `json:"filters,omitempty"`
	Multimodal      bool           `json:"multimodal,omitempty"`
	SystemPrompt    *string        `json:"system_prompt,omitempty"`
	ProviderAPIKey  *string        `json:"provider_api_key,omitempty"`
	ProviderBaseURL *string        `json:"provider_base_url,omitempty"`
}

type ChatElementRef struct {
	DocumentID   *string        `json:"document_id"`
	ElementIndex int            `json:"element_index"`
	Kind         string         `json:"kind"`
	Text         string         `json:"text"`
	Summary      *string        `json:"summary"`
	Caption      *string        `json:"caption"`
	AssetPath    *string        `json:"asset_path"`
	PageNo       *int           `json:"page_no"`
	BBox         any            `json:"bbox"`
	Metadata     map[string]any `json:"metadata"`
}

type ChatSource struct {
	ID                 string           `json:"id"`
	Text               string           `json:"text"`
	Score              float64          `json:"score"`
	DocumentID         *string          `json:"document_id"`
	DocumentFilename   *string          `json:"document_filename"`
	ChunkIndex         *int             `json:"chunk_index"`
	PageNo             *int             `json:"page_no"`
	CharStart          *int             `json:"char_start"`
	CharEnd            *int             `json:"char_end"`
	MultimodalElements []ChatElementRef `json:"multimodal_elements"`
	Metadata           map[string]any   `json:"metadata"`
}

type ChatMessage struct {
	ID            uuid.UUID         `json:"id"`
	Role          ChatRole          `json:"role"`
	Content       string            `json:"content"`
	Status        ChatMessageStatus `json:"status"`
	ErrorMessage  *string           `json:"error_message"`
	ModelProvider *string           `json:"model_provider"`
	Model         *string           `json:"model"`
	Retrieval     map[string]any    `json:"retrieval"`
	Sources       []ChatSource      `json:"sources"`
	CreatedAt     time.Time         `json:"created_at"`
}

type ChatCreateResponse struct {
	Message          ChatMessage   `json:"message"`
	AssistantMessage ChatMessage   `json:"assistant_message"`
	Sources          []ChatSource  `json:"sources"`
	Timings          *QueryTimings `json:"timings"`
}

type ChatSourcesEvent struct {
	Collection string       `json:"collection"`
	Sources    []ChatSource `json:"sources"`
	Timings    QueryTimings `json:"timings"`
}

type ChatDeltaEvent struct {
	Delta string `json:"delta"`
}

type ChatErrorEvent struct {
	Error string `json:"error"`
}

type ChatQuestionSuggestionsRequest struct {
	Collection  string   `json:"collection"`
	Model       *string  `json:"model,omitempty"`
	Temperature *float64 `json:"temperature,omitempty"`
}

type ChatQuestionSuggestionsResponse struct {
	Collection  string     `json:"collection"`
	Questions   []string   `json:"questions"`
	GeneratedAt *time.Time `json:"generated_at"`
	Model       *string    `json:"model"`
}

func chatDeclarations() []declaration {
	return []declaration{
		enumOf(ChatRoleUser, ChatRoleAssistant, ChatRoleSystem),
		enumOf(ChatProviderOpenAI, ChatProviderOpenAICompatible),
		enumOf(ChatMessageComplete, ChatMessageError),
		typeOf(ChatCreateRequest{}),
		typeOf(ChatElementRef{}),
		typeOf(ChatSource{}),
		typeOf(ChatMessage{}),
		typeOf(ChatCreateResponse{}),
		typeOf(ChatSourcesEvent{}),
		typeOf(ChatDeltaEvent{}),
		typeOf(ChatErrorEvent{}),
		typeOf(ChatQuestionSuggestionsRequest{}),
		typeOf(ChatQuestionSuggestionsResponse{}),
	}
}
