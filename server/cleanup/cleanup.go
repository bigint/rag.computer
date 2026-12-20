package cleanup

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/bigint/rag.computer/server/auth"
	"github.com/bigint/rag.computer/server/core"
	"github.com/bigint/rag.computer/server/hub"
	"github.com/bigint/rag.computer/server/settings"
	"github.com/bigint/rag.computer/server/store"
)

const (
	every        = 24 * time.Hour
	sweepTimeout = 30 * time.Minute
	deleteChunk  = 5000
	keepReplays  = 24 * time.Hour
)

func Lead(ctx context.Context, c *core.Core) {
	for {
		sweep(ctx, c)
		if !hub.Sleep(ctx, every) {
			return
		}
	}
}

type prune struct {
	name  string
	table string
	where string
	arg   func(now time.Time) any
}

func prunes(ctx context.Context, c *core.Core) []prune {
	days := func(key string) func(time.Time) any {
		retain := c.Settings.Int(ctx, key)
		return func(now time.Time) any { return now.AddDate(0, 0, -retain) }
	}
	hours := c.Settings.Int(ctx, settings.UploadSessionRetHours)
	return []prune{
		{"query logs", "query_log", "created_at < $1", days(settings.QueryLogRetentionDays)},
		{"access logs", "access_log", "created_at < $1", days(settings.AccessLogRetentionDays)},
		{"webhook deliveries", "webhook_deliveries", "created_at < $1", days(settings.WebhookDeliveryRetDays)},
		{"upload sessions", "upload_sessions",
			"updated_at < $1 AND status IN ('complete', 'failed', 'canceled')",
			func(now time.Time) any { return now.Add(-time.Duration(hours) * time.Hour) }},
		{"idempotency keys", "idempotency_keys", "COALESCE(completed_at, created_at) < $1",
			func(now time.Time) any { return now.Add(-keepReplays) }},
	}
}

func sweep(ctx context.Context, c *core.Core) {
	ctx, cancel := context.WithTimeout(ctx, sweepTimeout)
	defer cancel()
	now := store.Now()
	for _, p := range prunes(ctx, c) {
		deleted, err := deleteOld(ctx, c.Store, p, now)
		if err != nil {
			if ctx.Err() == nil {
				slog.Warn("cleanup: couldn't prune", "what", p.name, "error", err.Error())
			}
			continue
		}
		if deleted > 0 {
			slog.Info("cleanup: pruned old rows", "what", p.name, "deleted", deleted)
		}
	}
	expired, err := auth.DeleteExpiredSessions(ctx, c.Store.WritePool())
	switch {
	case err != nil:
		slog.Warn("cleanup: couldn't delete expired sessions", "error", err.Error())
	case expired > 0:
		slog.Info("cleanup: deleted expired sessions", "deleted", expired)
	}
	sweepStaged(ctx, c)
}

func deleteOld(ctx context.Context, st *store.Store, p prune, now time.Time) (int64, error) {
	statement := fmt.Sprintf("DELETE FROM %s WHERE ctid = ANY(ARRAY(SELECT ctid FROM %s WHERE %s LIMIT %d))",
		p.table, p.table, p.where, deleteChunk)
	cutoff := p.arg(now)
	var total int64
	for {
		tag, err := st.WritePool().Exec(ctx, statement, cutoff)
		if err != nil {
			return total, err
		}
		total += tag.RowsAffected()
		if tag.RowsAffected() < deleteChunk {
			return total, nil
		}
	}
}
