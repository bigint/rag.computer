package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
)

func (s *AppState) handleTestPresetCredentials(w http.ResponseWriter, r *http.Request) error {
	if _, err := admin(r); err != nil {
		return err
	}
	input, err := httpapi.ReadJSON[model.EmbeddingCredentialsInput](r)
	if err != nil {
		return err
	}
	var invalid form.FieldErrors
	if !presetIsProvider(input.Provider) {
		invalid.Add("provider", "must be openai, openai_compatible, cohere or voyage")
	}
	if name := strings.TrimSpace(input.Model); name == "" || len([]rune(name)) > presetMaxModel {
		invalid.Add("model", fmt.Sprintf("must be 1 to %d characters", presetMaxModel))
	}
	if input.BaseURL != nil && len(*input.BaseURL) > presetMaxBaseURL {
		invalid.Add("base_url", fmt.Sprintf("must be at most %d characters", presetMaxBaseURL))
	}
	if err := invalid.Err(); err != nil {
		return err
	}
	err = s.Embed.Verify(r.Context(), string(input.Provider), strings.TrimSpace(input.Model),
		strings.TrimSpace(input.APIKey), presetTextOf(presetTrimmedOrNil(input.BaseURL)))
	if err := presetCredentialFailure(err); err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, presetProviderConnected)
}

func (s *AppState) handleTestPreset(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if _, err := admin(r); err != nil {
		return err
	}
	id, err := presetPathID(r)
	if err != nil {
		return err
	}
	preset, err := presetLoad(ctx, s.Core.Store.Read(), id)
	if err != nil {
		return err
	}
	key, err := s.presetOpenKey(preset)
	if err != nil {
		return err
	}
	if err := presetCredentialFailure(s.Embed.Verify(ctx, preset.Provider, preset.Model, key, presetTextOf(preset.BaseURL))); err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, presetProviderConnected)
}
