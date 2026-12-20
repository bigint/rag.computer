package chat

import (
	"unicode/utf8"

	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/model"
)

const (
	MaxRequestBytes      = 4 << 20
	maxMessageChars      = 200_000
	maxCollectionChars   = 120
	maxModelChars        = 120
	maxSystemPromptChars = 20_000
	maxProviderKeyChars  = 10_000
	maxBaseURLChars      = 2_000
	maxTemperature       = 2.0
)

func ValidateRequest(req model.ChatCreateRequest) error {
	var errs form.FieldErrors
	switch length := utf8.RuneCountInString(req.Message); {
	case length == 0:
		errs.Add("message", "Enter a message.")
	case length > maxMessageChars:
		errs.Add("message", "Keep the message under 200,000 characters.")
	}
	validateCollection(&errs, req.Collection)
	if req.ModelProvider != nil {
		switch *req.ModelProvider {
		case model.ChatProviderOpenAI, model.ChatProviderOpenAICompatible:
		default:
			errs.Add("model_provider", "Choose openai or openai_compatible.")
		}
	}
	validateModel(&errs, req.Model)
	validateTemperature(&errs, req.Temperature)
	if req.TopK != nil && (*req.TopK < 1 || *req.TopK > maxTopK) {
		errs.Add("top_k", "Choose a top_k between 1 and 100.")
	}
	if req.SearchMode != nil {
		switch *req.SearchMode {
		case model.SearchSemantic, model.SearchKeyword, model.SearchHybrid:
		default:
			errs.Add("search_mode", "Choose semantic, keyword or hybrid.")
		}
	}
	if req.SystemPrompt != nil && utf8.RuneCountInString(*req.SystemPrompt) > maxSystemPromptChars {
		errs.Add("system_prompt", "Keep the system prompt under 20,000 characters.")
	}
	if req.ProviderAPIKey != nil && utf8.RuneCountInString(*req.ProviderAPIKey) > maxProviderKeyChars {
		errs.Add("provider_api_key", "That API key is too long.")
	}
	if req.ProviderBaseURL != nil && utf8.RuneCountInString(*req.ProviderBaseURL) > maxBaseURLChars {
		errs.Add("provider_base_url", "Keep the base URL under 2,000 characters.")
	}
	return errs.Err()
}

func ValidateSuggestionsRequest(req model.ChatQuestionSuggestionsRequest) error {
	var errs form.FieldErrors
	validateCollection(&errs, req.Collection)
	validateModel(&errs, req.Model)
	validateTemperature(&errs, req.Temperature)
	return errs.Err()
}

func ValidateCollectionName(name string) error {
	var errs form.FieldErrors
	validateCollection(&errs, name)
	return errs.Err()
}

func validateCollection(errs *form.FieldErrors, name string) {
	switch length := utf8.RuneCountInString(name); {
	case length == 0:
		errs.Add("collection", "Choose a collection.")
	case length > maxCollectionChars:
		errs.Add("collection", "Keep the collection name under 120 characters.")
	}
}

func validateModel(errs *form.FieldErrors, name *string) {
	if name == nil {
		return
	}
	if length := utf8.RuneCountInString(*name); length == 0 || length > maxModelChars {
		errs.Add("model", "Enter a model name of 1 to 120 characters.")
	}
}

func validateTemperature(errs *form.FieldErrors, temperature *float64) {
	if temperature != nil && (*temperature < 0 || *temperature > maxTemperature) {
		errs.Add("temperature", "Choose a temperature between 0 and 2.")
	}
}
