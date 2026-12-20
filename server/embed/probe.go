package embed

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/urlsafe"
)

const (
	probeTTL     = 30 * time.Second
	probeTimeout = 10 * time.Second
)

const (
	CategoryAuthFailed    = "auth_failed"
	CategoryRateLimited   = "rate_limited"
	CategoryTimeout       = "timeout"
	CategoryUnreachable   = "unreachable"
	CategoryMisconfigured = "misconfigured"
	CategoryNotConfigured = "not_configured"
	CategoryUnknown       = "unknown"
)

var ErrNoProbeTarget = errors.New("No embedding provider is configured.")

type ProbeError struct {
	Category string
	Err      error
}

func (e *ProbeError) Error() string {
	switch e.Category {
	case CategoryAuthFailed:
		return "The embedding provider rejected the API key."
	case CategoryRateLimited:
		return "The embedding provider is rate limiting requests."
	case CategoryTimeout:
		return "The embedding provider didn't respond in time."
	case CategoryUnreachable:
		return "The embedding provider couldn't be reached."
	case CategoryMisconfigured:
		return "The embedding provider is misconfigured."
	case CategoryNotConfigured:
		return ErrNoProbeTarget.Error()
	}
	return "The embedding provider check failed."
}

func (e *ProbeError) Unwrap() error {
	return e.Err
}

func Category(err error) string {
	var perr *ProbeError
	if errors.As(err, &perr) {
		return perr.Category
	}
	var provider *ProviderError
	var dimension *DimensionError
	var netErr net.Error
	switch {
	case err == nil:
		return ""
	case errors.Is(err, ErrNoProbeTarget):
		return CategoryNotConfigured
	case errors.As(err, &provider):
		switch {
		case provider.Status == http.StatusUnauthorized || provider.Status == http.StatusForbidden:
			return CategoryAuthFailed
		case provider.RateLimited():
			return CategoryRateLimited
		case provider.Status == http.StatusNotFound || provider.Status == http.StatusBadRequest ||
			provider.Status == http.StatusUnprocessableEntity:
			return CategoryMisconfigured
		}
		return CategoryUnknown
	case urlsafe.IsUnsafe(err), errors.Is(err, ErrMissingBaseURL), errors.Is(err, ErrUnknownProvider),
		errors.As(err, &dimension):
		return CategoryMisconfigured
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &netErr) && netErr.Timeout():
		return CategoryTimeout
	case errors.As(err, &netErr):
		return CategoryUnreachable
	}
	return CategoryUnknown
}

func (s *Service) Probe(ctx context.Context) (string, error) {
	s.probeMu.Lock()
	defer s.probeMu.Unlock()
	if !s.probeAt.IsZero() && time.Since(s.probeAt) < probeTTL {
		return s.probeFrom, s.probeErr
	}
	source, err := s.probe(ctx)
	if ctx.Err() == nil {
		s.probeAt, s.probeFrom, s.probeErr = time.Now(), source, err
	}
	return source, err
}

func (s *Service) probe(ctx context.Context) (string, error) {
	id, source, err := s.probeTarget(ctx)
	if err != nil {
		return "", &ProbeError{Category: Category(err), Err: err}
	}
	sp, err := specFor(id.Provider)
	if err != nil {
		return source, &ProbeError{Category: CategoryMisconfigured, Err: err}
	}
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	client, root, err := s.connect(ctx, sp, id)
	if err == nil {
		_, err = s.withRetries(ctx, id, probeRetries, func(callCtx context.Context) ([][]float32, error) {
			return sp.call(callCtx, client, root, id, []string{"health check"}, inputQuery)
		})
	}
	if err != nil {
		category := Category(err)
		slog.Warn("embed: health check failed", "provider", id.Provider, "source", source, "category", category,
			"error", err.Error())
		return source, &ProbeError{Category: category, Err: err}
	}
	return source, nil
}

func (s *Service) probeTarget(ctx context.Context) (catalog.Embedding, string, error) {
	runtime := catalog.RuntimeDefault(ctx, s.core)
	if runtime.APIKey != "" || (runtime.Provider == "openai_compatible" && strings.TrimSpace(runtime.BaseURL) != "") {
		return runtime, "settings", nil
	}
	db := s.core.Store.Read()
	var presetID uuid.UUID
	err := db.QueryRow(ctx, "SELECT id FROM embedding_presets ORDER BY created_at, id LIMIT 1").Scan(&presetID)
	switch {
	case err == nil:
		id, err := catalog.Preset(ctx, s.core, presetID)
		return id, "preset", err
	case !errors.Is(err, pgx.ErrNoRows):
		return catalog.Embedding{}, "", err
	}
	col, err := catalog.Scan(db.QueryRow(ctx, "SELECT "+catalog.Columns+
		" FROM collections WHERE embedding_preset_id IS NULL AND embedding_api_key_sealed IS NOT NULL ORDER BY created_at, id LIMIT 1"))
	switch {
	case err == nil:
		id, err := catalog.EmbeddingFor(ctx, s.core, col)
		return id, "collection", err
	case errors.Is(err, catalog.ErrNotFound):
		return catalog.Embedding{}, "", ErrNoProbeTarget
	}
	return catalog.Embedding{}, "", err
}
