package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/embed"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
)

type collectionEmbedding struct {
	Provider  string
	Model     string
	APIKey    string
	BaseURL   *string
	Dimension int
	PresetID  *uuid.UUID
}

func collectionBadEmbedding(message string) error {
	return httpapi.ErrMessage(http.StatusBadRequest, message)
}

func collectionFirstText(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func collectionKnownDimension(provider, modelName string) int {
	for _, m := range embed.Models() {
		if string(m.Provider) == provider && m.Model == modelName {
			return m.Dimension
		}
	}
	return 0
}

func (s *AppState) collectionResolveEmbedding(ctx context.Context, input model.CollectionInput) (collectionEmbedding, error) {
	var preset *presetRow
	var presetOpenKey string
	if raw := presetTrimmedOrNil(input.EmbeddingPresetID); raw != nil {
		id, err := uuid.Parse(*raw)
		if err != nil {
			return collectionEmbedding{}, collectionBadEmbedding("That embedding_preset_id isn't a valid ID.")
		}
		preset, err = presetLoad(ctx, s.Core.Store.Read(), id)
		if errors.Is(err, presetErrMissing) {
			return collectionEmbedding{}, collectionBadEmbedding("No such embedding preset.")
		}
		if err != nil {
			return collectionEmbedding{}, err
		}
		if presetOpenKey, err = s.presetOpenKey(preset); err != nil {
			return collectionEmbedding{}, err
		}
	}
	defaults := catalog.RuntimeDefault(ctx, s.Core)
	var fromPreset collectionEmbedding
	if preset != nil {
		fromPreset = collectionEmbedding{Provider: preset.Provider, Model: preset.Model, APIKey: presetOpenKey,
			BaseURL: preset.BaseURL, Dimension: preset.Dimension}
	}
	bodyProvider := ""
	if input.EmbeddingProvider != nil {
		bodyProvider = string(*input.EmbeddingProvider)
	}
	bodyModel := strings.TrimSpace(presetTextOf(input.EmbeddingModel))
	out := collectionEmbedding{
		Provider: collectionFirstText(bodyProvider, fromPreset.Provider, defaults.Provider),
		Model:    collectionFirstText(bodyModel, fromPreset.Model, defaults.Model),
		APIKey:   collectionFirstText(strings.TrimSpace(presetTextOf(input.EmbeddingAPIKey)), fromPreset.APIKey, defaults.APIKey),
	}
	if base := collectionFirstText(presetTextOf(presetTrimmedOrNil(input.EmbeddingBaseURL)), presetTextOf(fromPreset.BaseURL), defaults.BaseURL); base != "" {
		out.BaseURL = &base
	}
	if !presetIsProvider(model.EmbeddingProvider(out.Provider)) {
		return collectionEmbedding{}, collectionBadEmbedding(fmt.Sprintf(
			"Unsupported embedding provider %q. Use openai, openai_compatible, cohere or voyage.", out.Provider))
	}
	explicitDimension := input.Dimension != nil || fromPreset.Dimension > 0
	if out.Provider == string(model.ProviderOpenAICompatible) {
		if out.BaseURL == nil {
			return collectionEmbedding{}, collectionBadEmbedding("Set embedding_base_url: the openai_compatible provider needs one.")
		}
		if !explicitDimension {
			return collectionEmbedding{}, collectionBadEmbedding(
				"Set dimension for the openai_compatible provider to the output size of your endpoint's model.")
		}
	}
	if out.APIKey == "" {
		return collectionEmbedding{}, collectionBadEmbedding(fmt.Sprintf("The %s embedding provider needs an API key.", out.Provider))
	}
	switch {
	case input.Dimension != nil:
		out.Dimension = *input.Dimension
	case fromPreset.Dimension > 0:
		out.Dimension = fromPreset.Dimension
	case bodyModel == "" && preset == nil:
		out.Dimension = defaults.Dimension
	default:
		out.Dimension = collectionKnownDimension(out.Provider, out.Model)
		if out.Dimension == 0 {
			out.Dimension = defaults.Dimension
		}
	}
	if out.Dimension < 1 || out.Dimension > collectionMaxDimension {
		return collectionEmbedding{}, collectionBadEmbedding(fmt.Sprintf("The dimension must be from 1 to %d.", collectionMaxDimension))
	}
	err := s.Embed.Verify(ctx, out.Provider, out.Model, out.APIKey, presetTextOf(out.BaseURL))
	if err != nil {
		return collectionEmbedding{}, collectionRejectedKey(err)
	}
	if preset != nil {
		out.PresetID = &preset.ID
	}
	return out, nil
}

func collectionRejectedKey(err error) error {
	check := embed.CheckResult(err)
	message := check.Message
	if message != "" {
		message = strings.ToLower(message[:1]) + message[1:]
	}
	return httpapi.ErrCode(http.StatusUnprocessableEntity, check.Code, "Couldn't verify the embedding provider: "+message)
}
