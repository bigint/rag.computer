package embed

import (
	"context"
	"log/slog"
	"time"

	"github.com/bigint/rag.computer/server/settings"
)

const (
	purgeEvery   = 24 * time.Hour
	purgeTimeout = 5 * time.Minute
)

func (s *Service) Lead(ctx context.Context) {
	for {
		s.purge(ctx)
		if !sleep(ctx, purgeEvery) {
			return
		}
	}
}

func (s *Service) purge(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, purgeTimeout)
	defer cancel()
	stale, err := s.purgeStale(ctx, s.core.Settings.Int(ctx, settings.EmbeddingCacheRetDays))
	if err != nil {
		if ctx.Err() == nil {
			slog.Warn("embed: couldn't purge stale cache rows", "error", err.Error())
		}
		return
	}
	extra, err := s.purgeToRows(ctx, s.core.Settings.Int(ctx, settings.EmbeddingCacheMaxRows))
	if err != nil {
		if ctx.Err() == nil {
			slog.Warn("embed: couldn't trim the cache", "error", err.Error())
		}
		return
	}
	if stale+extra > 0 {
		slog.Info("embed: purged cache rows", "stale", stale, "over_limit", extra)
	}
}
