package chat

import (
	"context"
	"regexp"
	"strings"
	"unicode"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/search"
	"github.com/bigint/rag.computer/server/settings"
)

const (
	defaultTopK = 5
	maxTopK     = 100
)

var (
	queryTokenPattern      = regexp.MustCompile(`[a-zA-Z0-9][a-zA-Z0-9_.:-]*`)
	identifierTokenPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{11,}$`)
)

func (s *Service) Prepare(ctx context.Context, caller Caller, c *catalog.Collection, req model.ChatCreateRequest) (*Turn, error) {
	filters := search.MergeFilters(req.Filters, caller.ForcedFilters)
	provider, err := resolveProvider(req.ModelProvider, s.core.Settings.String(ctx, settings.ChatProvider))
	if err != nil {
		return nil, err
	}
	modelName := s.core.Settings.String(ctx, settings.ChatModel)
	if req.Model != nil && *req.Model != "" {
		modelName = *req.Model
	}
	systemPrompt := DefaultSystemPrompt
	if req.SystemPrompt != nil && *req.SystemPrompt != "" {
		systemPrompt = *req.SystemPrompt
	}
	multimodal := req.Multimodal && c.MultimodalEnabled
	topK := c.DefaultTopK
	if req.TopK != nil {
		topK = *req.TopK
	}
	if topK == 0 {
		topK = defaultTopK
	}
	topK = max(1, min(topK, maxTopK))
	requestedMode := model.SearchMode(c.DefaultSearchMode)
	if req.SearchMode != nil {
		requestedMode = *req.SearchMode
	}
	if requestedMode == "" {
		requestedMode = model.SearchSemantic
	}
	mode := effectiveSearchMode(requestedMode, req.Message)
	minScore := c.DefaultMinScore
	if req.MinScore != nil {
		minScore = req.MinScore
	}
	temperature := s.core.Settings.Float(ctx, settings.ChatTemperature)
	if req.Temperature != nil {
		temperature = *req.Temperature
	}
	credential, err := s.credential(ctx, caller.UserID, req.ProviderAPIKey)
	if err != nil {
		return nil, err
	}
	baseURL, err := s.baseURL(ctx, req.ProviderBaseURL)
	if err != nil {
		return nil, err
	}
	if err := guardInstanceKey(credential, baseURL, req.ProviderBaseURL); err != nil {
		return nil, err
	}

	outcome, err := s.search.Query(ctx, search.Scope{}, c, model.QueryRequest{
		Query:      truncateRunes(req.Message, search.MaxQueryChars),
		TopK:       &topK,
		Filters:    filters,
		MinScore:   minScore,
		SearchMode: &mode,
		Rerank:     req.Rerank,
		Multimodal: req.Multimodal,
	})
	if err != nil {
		return nil, err
	}
	sources, err := s.chatSources(ctx, c, req.Message, filters, outcome.Results)
	if err != nil {
		return nil, err
	}
	var timings model.QueryTimings
	if outcome.Timings != nil {
		timings = *outcome.Timings
	}
	retrievalFilters := filters
	if retrievalFilters == nil {
		retrievalFilters = map[string]any{}
	}
	retrieval := map[string]any{
		"collection":            c.Name,
		"query":                 req.Message,
		"top_k":                 topK,
		"search_mode":           mode,
		"requested_search_mode": requestedMode,
		"min_score":             minScore,
		"rerank":                req.Rerank,
		"multimodal":            multimodal,
		"filters":               retrievalFilters,
		"sources":               sources,
		"timings":               timings,
	}
	return &Turn{
		Collection:  c.Name,
		UserMessage: newMessage(model.ChatRoleUser, req.Message, nil, nil),
		Messages: modelMessages(systemPrompt, c.Name, sources, req.Message,
			s.core.Settings.Int(ctx, settings.ChatMaxContextChars), multimodal),
		Sources:       sources,
		Timings:       timings,
		Retrieval:     retrieval,
		ModelProvider: provider,
		Model:         modelName,
		Temperature:   temperature,
		Credential:    credential,
		BaseURL:       baseURL,
	}, nil
}

func effectiveSearchMode(mode model.SearchMode, message string) model.SearchMode {
	if mode != model.SearchSemantic {
		return mode
	}
	for _, token := range queryTokenPattern.FindAllString(message, -1) {
		if len(token) >= 2 && isIdentifierToken(strings.ToLower(token)) {
			return model.SearchHybrid
		}
	}
	return mode
}

func isIdentifierToken(token string) bool {
	return identifierTokenPattern.MatchString(token) && strings.IndexFunc(token, unicode.IsDigit) >= 0
}
