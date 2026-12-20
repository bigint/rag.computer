package ingest

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/store"
)

type job struct {
	id           uuid.UUID
	collectionID uuid.UUID
	filename     string
	filePath     string
	metadata     map[string]any
	attempt      int
}

func (j *job) idText() string {
	return j.id.String()
}

const owned = "id = $1 AND status = 'processing' AND attempts = $2"

func (w *Worker) claim(ctx context.Context) (*job, error) {
	var j job
	err := w.core.Store.WritePool().QueryRow(ctx, `UPDATE documents
SET status = 'processing', lease_until = now() + make_interval(secs => $1), attempts = attempts + 1, updated_at = $2
WHERE id = (
    SELECT id FROM documents
    WHERE status = 'pending' AND run_after <= now()
    ORDER BY run_after, id
    FOR UPDATE SKIP LOCKED
    LIMIT 1
)
RETURNING id, collection_id, filename, file_path, metadata, attempts`,
		leaseFor.Seconds(), store.Now()).
		Scan(&j.id, &j.collectionID, &j.filename, &j.filePath, &j.metadata, &j.attempt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if j.metadata == nil {
		j.metadata = map[string]any{}
	}
	return &j, nil
}

func (w *Worker) execOwned(ctx context.Context, db store.DB, j *job, set string, args ...any) error {
	tag, err := db.Exec(ctx, "UPDATE documents SET "+set+" WHERE "+owned, append([]any{j.id, j.attempt}, args...)...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errCancelled
	}
	return nil
}

func (w *Worker) renew(ctx context.Context, j *job, lost context.CancelCauseFunc) {
	ticker := time.NewTicker(renewEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		err := w.execOwned(ctx, w.core.Store.WritePool(), j,
			"lease_until = now() + make_interval(secs => $3)", leaseFor.Seconds())
		switch {
		case errors.Is(err, errCancelled):
			lost(errCancelled)
			return
		case err != nil && ctx.Err() == nil:
			slog.Warn("ingest: couldn't renew a lease", "document_id", j.idText(), "error", err.Error())
		}
	}
}
