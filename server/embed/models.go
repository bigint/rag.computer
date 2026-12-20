package embed

import (
	"slices"

	"github.com/bigint/rag.computer/server/model"
)

var available = []model.EmbeddingModel{
	{Provider: model.ProviderOpenAI, Model: "text-embedding-3-small", Dimension: 1536, Description: "OpenAI small embedding model."},
	{Provider: model.ProviderOpenAI, Model: "text-embedding-3-large", Dimension: 3072, Description: "OpenAI large embedding model."},
	{Provider: model.ProviderOpenAI, Model: "text-embedding-ada-002", Dimension: 1536, Description: "OpenAI previous-generation embedding model."},
	{Provider: model.ProviderCohere, Model: "embed-v4.0", Dimension: 1536, Description: "Cohere multimodal, multilingual model with flexible dimensions (256 to 1536)."},
	{Provider: model.ProviderCohere, Model: "embed-english-v3.0", Dimension: 1024, Description: "Cohere English embedding model."},
	{Provider: model.ProviderCohere, Model: "embed-multilingual-v3.0", Dimension: 1024, Description: "Cohere multilingual model (100+ languages)."},
	{Provider: model.ProviderCohere, Model: "embed-english-light-v3.0", Dimension: 384, Description: "Cohere lightweight English model."},
	{Provider: model.ProviderCohere, Model: "embed-multilingual-light-v3.0", Dimension: 384, Description: "Cohere lightweight multilingual model."},
	{Provider: model.ProviderVoyage, Model: "voyage-4-large", Dimension: 1024, Description: "Voyage AI flagship general-purpose model."},
	{Provider: model.ProviderVoyage, Model: "voyage-4", Dimension: 1024, Description: "Voyage AI general-purpose model."},
	{Provider: model.ProviderVoyage, Model: "voyage-4-lite", Dimension: 1024, Description: "Voyage AI fast, low-cost general-purpose model."},
	{Provider: model.ProviderVoyage, Model: "voyage-3-large", Dimension: 1024, Description: "Voyage AI previous flagship general-purpose model."},
	{Provider: model.ProviderVoyage, Model: "voyage-3.5", Dimension: 1024, Description: "Voyage AI default general-purpose model."},
	{Provider: model.ProviderVoyage, Model: "voyage-3.5-lite", Dimension: 1024, Description: "Voyage AI cheap general-purpose model."},
	{Provider: model.ProviderVoyage, Model: "voyage-code-3", Dimension: 1024, Description: "Voyage AI code-tuned model."},
	{Provider: model.ProviderVoyage, Model: "voyage-finance-2", Dimension: 1024, Description: "Voyage AI finance-domain model."},
	{Provider: model.ProviderVoyage, Model: "voyage-law-2", Dimension: 1024, Description: "Voyage AI legal-domain model."},
	{Provider: model.ProviderOpenAICompatible, Model: "(custom)", Dimension: 1024,
		Description: "Any OpenAI-compatible endpoint, such as Ollama, vLLM, TEI, Infinity, LiteLLM or Azure OpenAI. Set the base URL, model name and dimension yourself."},
}

func Models() []model.EmbeddingModel {
	return slices.Clone(available)
}
