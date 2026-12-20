package catalog

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/core"
	"github.com/bigint/rag.computer/server/settings"
	"github.com/bigint/rag.computer/server/vault"
)

type Embedding struct {
	Provider  string
	Model     string
	BaseURL   string
	APIKey    string
	Dimension int
	PresetID  *uuid.UUID
}

func (e Embedding) Identity() string {
	return e.Provider + "|" + e.Model + "|" + e.BaseURL
}

func EmbeddingFor(ctx context.Context, c *core.Core, col *Collection) (Embedding, error) {
	if col.EmbeddingPresetID != nil {
		return Preset(ctx, c, *col.EmbeddingPresetID)
	}
	e := Embedding{Provider: col.EmbeddingProvider, Model: col.EmbeddingModel, Dimension: col.Dimension}
	if col.EmbeddingBaseURL != nil {
		e.BaseURL = *col.EmbeddingBaseURL
	}
	key, err := c.Vault.OpenOptional(vault.BindingCollectionEmbeddingKey(col.ID), col.EmbeddingAPIKeySealed)
	if err != nil {
		return Embedding{}, err
	}
	if key == "" {
		key = c.Settings.Secret(ctx, settings.EmbeddingAPIKey)
	}
	e.APIKey = key
	return e, nil
}

func Preset(ctx context.Context, c *core.Core, id uuid.UUID) (Embedding, error) {
	var (
		e       Embedding
		sealed  []byte
		baseURL *string
	)
	err := c.Store.Read().QueryRow(ctx,
		"SELECT provider, model, api_key_sealed, base_url, dimension FROM embedding_presets WHERE id = $1", id).
		Scan(&e.Provider, &e.Model, &sealed, &baseURL, &e.Dimension)
	if errors.Is(err, pgx.ErrNoRows) {
		return Embedding{}, errors.New("No such embedding preset.")
	}
	if err != nil {
		return Embedding{}, err
	}
	if baseURL != nil {
		e.BaseURL = *baseURL
	}
	key, err := c.Vault.OpenString(vault.BindingPresetKey(id), sealed)
	if err != nil {
		return Embedding{}, err
	}
	e.APIKey = key
	e.PresetID = &id
	return e, nil
}

func RuntimeDefault(ctx context.Context, c *core.Core) Embedding {
	return Embedding{
		Provider:  c.Settings.String(ctx, settings.EmbeddingProvider),
		Model:     c.Settings.String(ctx, settings.EmbeddingModel),
		BaseURL:   c.Settings.String(ctx, settings.EmbeddingBaseURL),
		APIKey:    c.Settings.Secret(ctx, settings.EmbeddingAPIKey),
		Dimension: c.Settings.Int(ctx, settings.EmbeddingDimension),
	}
}
