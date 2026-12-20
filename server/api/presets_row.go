package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/embed"
	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/store"
	"github.com/bigint/rag.computer/server/vault"
)

const (
	presetMaxName          = 80
	presetMaxModel         = 120
	presetMaxBaseURL       = 500
	presetMinDimension     = 64
	collectionMaxDimension = 4096
)

var (
	presetErrMissing        = httpapi.ErrNotFound("embedding preset")
	presetErrNameTaken      = httpapi.ErrMessage(http.StatusConflict, "A preset with that name already exists.")
	presetProviderConnected = model.Status{Status: "ok", Message: "Embedding provider connection succeeded."}
)

type presetRow struct {
	ID        uuid.UUID
	Name      string
	Provider  string
	Model     string
	Sealed    []byte
	BaseURL   *string
	Dimension int
	CreatedAt time.Time
	UpdatedAt time.Time
}

const presetColumns = "id, name, provider, model, api_key_sealed, base_url, dimension, created_at, updated_at"

func presetScan(row pgx.Row) (*presetRow, error) {
	var p presetRow
	err := row.Scan(&p.ID, &p.Name, &p.Provider, &p.Model, &p.Sealed, &p.BaseURL, &p.Dimension, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, presetErrMissing
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func presetLoad(ctx context.Context, db store.DB, id uuid.UUID) (*presetRow, error) {
	return presetScan(db.QueryRow(ctx, "SELECT "+presetColumns+" FROM embedding_presets WHERE id = $1", id))
}

func (p *presetRow) view() model.EmbeddingPreset {
	return model.EmbeddingPreset{
		ID:        p.ID,
		Name:      p.Name,
		Provider:  model.EmbeddingProvider(p.Provider),
		Model:     p.Model,
		BaseURL:   p.BaseURL,
		Dimension: p.Dimension,
		HasAPIKey: len(p.Sealed) > 0,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}

func (s *AppState) presetOpenKey(p *presetRow) (string, error) {
	return s.Core.Vault.OpenOptional(vault.BindingPresetKey(p.ID), p.Sealed)
}

func presetPathID(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return uuid.UUID{}, presetErrMissing
	}
	return id, nil
}

func presetIsProvider(p model.EmbeddingProvider) bool {
	return slices.Contains(model.EmbeddingProviders, p)
}

func presetCredentialFailure(err error) error {
	check := embed.CheckResult(err)
	if check.OK {
		return nil
	}
	return httpapi.ErrCode(http.StatusUnprocessableEntity, check.Code, check.Message)
}

func presetTrimmedOrNil(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func presetTextOf(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func presetCheckFields(invalid *form.FieldErrors, input model.EmbeddingPresetInput) {
	if input.Name != nil {
		if name := strings.TrimSpace(*input.Name); name == "" || len([]rune(name)) > presetMaxName {
			invalid.Add("name", fmt.Sprintf("must be 1 to %d characters", presetMaxName))
		}
	}
	if input.Provider != nil && !presetIsProvider(*input.Provider) {
		invalid.Add("provider", "must be openai, openai_compatible, cohere or voyage")
	}
	if input.Model != nil {
		if name := strings.TrimSpace(*input.Model); name == "" || len([]rune(name)) > presetMaxModel {
			invalid.Add("model", fmt.Sprintf("must be 1 to %d characters", presetMaxModel))
		}
	}
	if input.APIKey != nil && strings.TrimSpace(*input.APIKey) == "" {
		invalid.Add("api_key", "can't be blank")
	}
	if input.BaseURL != nil && len(*input.BaseURL) > presetMaxBaseURL {
		invalid.Add("base_url", fmt.Sprintf("must be at most %d characters", presetMaxBaseURL))
	}
	if input.Dimension != nil && (*input.Dimension < presetMinDimension || *input.Dimension > collectionMaxDimension) {
		invalid.Add("dimension", fmt.Sprintf("must be from %d to %d", presetMinDimension, collectionMaxDimension))
	}
}

func presetUsers(ctx context.Context, db store.DB, id uuid.UUID) ([]string, error) {
	rows, err := db.Query(ctx, "SELECT name FROM collections WHERE embedding_preset_id = $1 ORDER BY name", id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func presetContainsAny(fields []string, wanted ...string) bool {
	return slices.ContainsFunc(fields, func(field string) bool { return slices.Contains(wanted, field) })
}
