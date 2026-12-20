package api

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/audit"
	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/hub"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/store"
	"github.com/bigint/rag.computer/server/vault"
)

func (s *AppState) presetsRoutes() httpapi.Routes {
	return httpapi.Routes{
		{Pattern: "GET /v1/admin/embedding-presets", Handler: s.handleListPresets},
		{Pattern: "POST /v1/admin/embedding-presets", Handler: s.handleCreatePreset},
		{Pattern: "POST /v1/admin/embedding-presets/test", Handler: s.handleTestPresetCredentials},
		{Pattern: "POST /v1/admin/embedding-presets/{id}/test", Handler: s.handleTestPreset},
		{Pattern: "PATCH /v1/admin/embedding-presets/{id}", Handler: s.handleUpdatePreset},
		{Pattern: "DELETE /v1/admin/embedding-presets/{id}", Handler: s.handleDeletePreset},
	}
}

func (s *AppState) handleListPresets(w http.ResponseWriter, r *http.Request) error {
	if _, err := admin(r); err != nil {
		return err
	}
	page, err := httpapi.ReadPage(r, 100, 500)
	if err != nil {
		return err
	}
	ctx := r.Context()
	db := s.Core.Store.Read()
	rows, err := db.Query(ctx, "SELECT "+presetColumns+
		" FROM embedding_presets ORDER BY created_at, id LIMIT $1 OFFSET $2", page.Limit, page.Offset)
	if err != nil {
		return err
	}
	presets, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.EmbeddingPreset, error) {
		p, err := presetScan(row)
		if err != nil {
			return model.EmbeddingPreset{}, err
		}
		return p.view(), nil
	})
	if err != nil {
		return err
	}
	var total int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM embedding_presets").Scan(&total); err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, model.EmbeddingPresetList{Presets: presets, Total: total})
}

func (s *AppState) handleCreatePreset(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if _, err := admin(r); err != nil {
		return err
	}
	input, err := httpapi.ReadJSON[model.EmbeddingPresetInput](r)
	if err != nil {
		return err
	}
	var invalid form.FieldErrors
	for field, missing := range map[string]bool{
		"name": input.Name == nil, "provider": input.Provider == nil, "model": input.Model == nil,
		"api_key": input.APIKey == nil, "dimension": input.Dimension == nil,
	} {
		if missing {
			invalid.Add(field, "can't be blank")
		}
	}
	presetCheckFields(&invalid, input)
	if err := invalid.Err(); err != nil {
		return err
	}
	name := strings.TrimSpace(*input.Name)
	provider := string(*input.Provider)
	modelName := strings.TrimSpace(*input.Model)
	apiKey := strings.TrimSpace(*input.APIKey)
	baseURL := presetTrimmedOrNil(input.BaseURL)
	if err := presetCredentialFailure(s.Embed.Verify(ctx, provider, modelName, apiKey, presetTextOf(baseURL))); err != nil {
		return err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	now := store.Now()
	preset, err := presetScan(tx.QueryRow(ctx,
		`INSERT INTO embedding_presets (id, name, provider, model, api_key_sealed, base_url, dimension, created_at, updated_at)
         VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8) RETURNING `+presetColumns,
		id, name, provider, modelName, s.Core.Vault.SealString(vault.BindingPresetKey(id), apiKey), baseURL,
		*input.Dimension, now))
	if store.IsUnique(err) {
		return presetErrNameTaken
	}
	if err != nil {
		return err
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "embedding_preset.create", "embedding_preset", id.String(),
		map[string]any{"name": name, "provider": provider, "model": modelName})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusCreated, preset.view())
}

func (s *AppState) handleUpdatePreset(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if _, err := admin(r); err != nil {
		return err
	}
	id, err := presetPathID(r)
	if err != nil {
		return err
	}
	input, err := httpapi.ReadJSON[model.EmbeddingPresetInput](r)
	if err != nil {
		return err
	}
	var invalid form.FieldErrors
	presetCheckFields(&invalid, input)
	if err := invalid.Err(); err != nil {
		return err
	}
	current, err := presetLoad(ctx, s.Core.Store.Read(), id)
	if err != nil {
		return err
	}
	next := *current
	var fields []string
	key, err := s.presetOpenKey(current)
	if err != nil {
		return err
	}
	if input.Name != nil {
		next.Name = strings.TrimSpace(*input.Name)
		fields = append(fields, "name")
	}
	if input.Provider != nil {
		next.Provider = string(*input.Provider)
		fields = append(fields, "provider")
	}
	if input.Model != nil {
		next.Model = strings.TrimSpace(*input.Model)
		fields = append(fields, "model")
	}
	if input.APIKey != nil {
		key = strings.TrimSpace(*input.APIKey)
		fields = append(fields, "api_key")
	}
	if input.BaseURL != nil {
		next.BaseURL = presetTrimmedOrNil(input.BaseURL)
		fields = append(fields, "base_url")
	}
	if input.Dimension != nil {
		next.Dimension = *input.Dimension
		fields = append(fields, "dimension")
	}
	if presetContainsAny(fields, "provider", "api_key", "model", "base_url") {
		if err := presetCredentialFailure(s.Embed.Verify(ctx, next.Provider, next.Model, key, presetTextOf(next.BaseURL))); err != nil {
			return err
		}
	}

	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	locked, err := presetScan(tx.QueryRow(ctx, "SELECT "+presetColumns+" FROM embedding_presets WHERE id = $1 FOR UPDATE", id))
	if err != nil {
		return err
	}
	users, err := presetUsers(ctx, tx, id)
	if err != nil {
		return err
	}
	if next.Dimension != locked.Dimension && len(users) > 0 {
		return httpapi.ErrMessage(http.StatusConflict, fmt.Sprintf(
			"This preset's dimension can't change while %d collection(s) use it: %s.", len(users), strings.Join(users, ", ")))
	}
	updated, err := presetScan(tx.QueryRow(ctx,
		`UPDATE embedding_presets SET name = $2, provider = $3, model = $4, api_key_sealed = $5, base_url = $6,
                dimension = $7, updated_at = $8
         WHERE id = $1 RETURNING `+presetColumns,
		id, next.Name, next.Provider, next.Model, s.Core.Vault.SealString(vault.BindingPresetKey(id), key),
		next.BaseURL, next.Dimension, store.Now()))
	if store.IsUnique(err) {
		return presetErrNameTaken
	}
	if err != nil {
		return err
	}
	if len(users) > 0 && presetContainsAny(fields, "provider", "model") {
		_, err = tx.Exec(ctx,
			`UPDATE collections SET embedding_provider = $2, embedding_model = $3, updated_at = $4
             WHERE embedding_preset_id = $1`, id, updated.Provider, updated.Model, store.Now())
		if err != nil {
			return err
		}
	}
	if fields == nil {
		fields = []string{}
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "embedding_preset.update", "embedding_preset", id.String(),
		map[string]any{"name": updated.Name, "fields": fields})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	if len(users) > 0 {
		s.Core.Live.Changed(hub.TopicCollections)
	}
	return httpapi.WriteJSON(w, http.StatusOK, updated.view())
}

func (s *AppState) handleDeletePreset(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if _, err := admin(r); err != nil {
		return err
	}
	id, err := presetPathID(r)
	if err != nil {
		return err
	}
	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	preset, err := presetScan(tx.QueryRow(ctx, "SELECT "+presetColumns+" FROM embedding_presets WHERE id = $1 FOR UPDATE", id))
	if err != nil {
		return err
	}
	users, err := presetUsers(ctx, tx, id)
	if err != nil {
		return err
	}
	if len(users) > 0 {
		return httpapi.ErrMessage(http.StatusConflict, fmt.Sprintf(
			"Preset is in use by %d collection(s): %s. Switch them to a different preset first.",
			len(users), strings.Join(users, ", ")))
	}
	if _, err := tx.Exec(ctx, "DELETE FROM embedding_presets WHERE id = $1", id); err != nil {
		return err
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "embedding_preset.delete", "embedding_preset", id.String(),
		map[string]any{"name": preset.Name})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, model.Status{Status: "ok", Message: "Preset deleted."})
}
