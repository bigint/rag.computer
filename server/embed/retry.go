package embed

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/urlsafe"
)

type retryPolicy struct {
	rateLimited int
	transient   int
}

var (
	documentRetries = retryPolicy{rateLimited: 60, transient: 3}
	queryRetries    = retryPolicy{rateLimited: 2, transient: 1}
	probeRetries    = retryPolicy{}
)

func transient(err error) bool {
	if err == nil || urlsafe.IsUnsafe(err) || errors.Is(err, context.Canceled) {
		return false
	}
	var perr *ProviderError
	if errors.As(err, &perr) {
		return perr.Status >= 500 || perr.Status == http.StatusRequestTimeout || perr.Status == http.StatusConflict
	}
	var dimension *DimensionError
	if errors.As(err, &dimension) || errors.Is(err, ErrCountMismatch) || errors.Is(err, ErrNonFinite) {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var netErr net.Error
	return errors.As(err, &netErr)
}

func (s *Service) withRetries(ctx context.Context, id catalog.Embedding, policy retryPolicy,
	call func(context.Context) ([][]float32, error)) ([][]float32, error) {
	rateAttempts, transientAttempts := 0, 0
	for {
		vectors, err := s.gated(ctx, id, call)
		if err == nil || ctx.Err() != nil {
			return vectors, err
		}
		switch {
		case isRateLimited(err):
			rateAttempts++
			if rateAttempts > policy.rateLimited {
				return nil, err
			}
			delay := rateLimitDelay(err, time.Duration(1<<min(rateAttempts, 5))*time.Second)
			slog.Warn("embed: rate limited, retrying", "provider", id.Provider, "model", id.Model,
				"attempt", rateAttempts, "retrying_in", delay.String())
			if !sleep(ctx, delay) {
				return nil, ctx.Err()
			}
		case transient(err):
			transientAttempts++
			if transientAttempts > policy.transient {
				return nil, err
			}
			delay := time.Duration(1<<(transientAttempts-1)) * time.Second
			slog.Warn("embed: request failed, retrying", "provider", id.Provider, "model", id.Model,
				"attempt", transientAttempts, "error", err.Error(), "retrying_in", delay.String())
			if !sleep(ctx, delay) {
				return nil, ctx.Err()
			}
		default:
			return nil, err
		}
	}
}
