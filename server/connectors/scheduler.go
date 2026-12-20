package connectors

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/bigint/rag.computer/server/hub"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/store"
)

const (
	scheduleEvery = time.Minute
	staleAfter    = 30 * time.Minute
	dueBatch      = 10
	staleNote     = "Sync stopped responding and was reset"
)

func (s *Service) Lead(ctx context.Context) {
	for {
		reaped, err := s.reap(ctx)
		if err != nil && ctx.Err() == nil {
			slog.Warn("connectors: couldn't reap stale syncs", "error", err.Error())
		}
		scheduled, err := s.scheduleDue(ctx)
		if err != nil && ctx.Err() == nil {
			slog.Warn("connectors: couldn't schedule due syncs", "error", err.Error())
		}
		if reaped+scheduled > 0 {
			s.core.Live.Changed(hub.TopicConnectors)
		}
		if !hub.Sleep(ctx, scheduleEvery) {
			return
		}
	}
}

func (s *Service) reap(ctx context.Context) (int, error) {
	tx, err := s.core.Store.Write(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(context.Background())
	now := store.Now()
	rows, err := tx.Query(ctx,
		`WITH stale AS (
             SELECT id FROM connector_sync_jobs
             WHERE status IN ('pending', 'running')
               AND (updated_at < $1 OR (status = 'running' AND lease_until < $2))
             FOR UPDATE SKIP LOCKED
         )
         UPDATE connector_sync_jobs j
         SET status = 'failed', error_message = $3, completed_at = $2, updated_at = $2, lease_until = NULL
         FROM stale WHERE j.id = stale.id
         RETURNING j.source_id`, now.Add(-staleAfter), now, staleNote)
	if err != nil {
		return 0, err
	}
	sources, err := pgx.CollectRows(rows, pgx.RowTo[pgtype.UUID])
	if err != nil {
		return 0, err
	}
	if len(sources) == 0 {
		return 0, nil
	}
	if _, err := tx.Exec(ctx,
		`UPDATE connector_sources
         SET status = 'error', last_error = $2, updated_at = $3::timestamptz,
             next_sync_at = CASE WHEN schedule_enabled THEN $3::timestamptz + make_interval(hours => sync_interval_hours) END
         WHERE id = ANY ($1) AND status = 'syncing'`, sources, staleNote, now); err != nil {
		return 0, err
	}
	return len(sources), tx.Commit(ctx)
}

func (s *Service) scheduleDue(ctx context.Context) (int, error) {
	tx, err := s.core.Store.Write(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(context.Background())
	rows, err := tx.Query(ctx,
		`SELECT `+sourceColumns+` FROM connector_sources
         WHERE schedule_enabled AND next_sync_at IS NOT NULL AND next_sync_at <= $1 AND status <> 'syncing'
         ORDER BY next_sync_at
         FOR UPDATE SKIP LOCKED
         LIMIT $2`, store.Now(), dueBatch)
	if err != nil {
		return 0, err
	}
	due, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Source, error) { return scanSource(row) })
	if err != nil {
		return 0, err
	}
	created := 0
	for i := range due {
		job, err := s.CreateJob(ctx, tx, &due[i], model.TriggerScheduled, nil)
		if errors.Is(err, ErrAlreadySyncing) {
			continue
		}
		if err != nil {
			return 0, err
		}
		if job.Status == model.SyncPending && job.StartedAt == nil {
			created++
		}
	}
	return created, tx.Commit(ctx)
}
