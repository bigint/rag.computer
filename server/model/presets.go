package model

import (
	"time"

	"github.com/google/uuid"
)

type EmbeddingProvider string

const (
	ProviderOpenAI           EmbeddingProvider = "openai"
	ProviderOpenAICompatible EmbeddingProvider = "openai_compatible"
	ProviderCohere           EmbeddingProvider = "cohere"
	ProviderVoyage           EmbeddingProvider = "voyage"
)

var EmbeddingProviders = []EmbeddingProvider{ProviderOpenAI, ProviderOpenAICompatible, ProviderCohere, ProviderVoyage}

type EmbeddingPreset struct {
	ID        uuid.UUID         `json:"id"`
	Name      string            `json:"name"`
	Provider  EmbeddingProvider `json:"provider"`
	Model     string            `json:"model"`
	BaseURL   *string           `json:"base_url"`
	Dimension int               `json:"dimension"`
	HasAPIKey bool              `json:"has_api_key"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

type EmbeddingPresetInput struct {
	Name      *string            `json:"name,omitempty"`
	Provider  *EmbeddingProvider `json:"provider,omitempty"`
	Model     *string            `json:"model,omitempty"`
	APIKey    *string            `json:"api_key,omitempty"`
	BaseURL   *string            `json:"base_url,omitempty" ts:"nullable"`
	Dimension *int               `json:"dimension,omitempty"`
}

type EmbeddingPresetList struct {
	Presets []EmbeddingPreset `json:"presets"`
	Total   int               `json:"total"`
}

type EmbeddingCredentialsInput struct {
	Provider EmbeddingProvider `json:"provider"`
	Model    string            `json:"model"`
	APIKey   string            `json:"api_key"`
	BaseURL  *string           `json:"base_url,omitempty" ts:"nullable"`
}

type EmbeddingModel struct {
	Provider    EmbeddingProvider `json:"provider"`
	Model       string            `json:"model"`
	Dimension   int               `json:"dimension"`
	Description string            `json:"description"`
}

type EmbeddingModelList struct {
	Models []EmbeddingModel `json:"models"`
}

type CredentialCheck struct {
	OK      bool   `json:"ok"`
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}

func presetsDeclarations() []declaration {
	return []declaration{
		enumOf(ProviderOpenAI, ProviderOpenAICompatible, ProviderCohere, ProviderVoyage),
		typeOf(EmbeddingPreset{}),
		typeOf(EmbeddingPresetInput{}),
		typeOf(EmbeddingPresetList{}),
		typeOf(EmbeddingCredentialsInput{}),
		typeOf(EmbeddingModel{}),
		typeOf(EmbeddingModelList{}),
		typeOf(CredentialCheck{}),
	}
}
