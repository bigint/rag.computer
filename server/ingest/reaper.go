package ingest

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/hub"
	"github.com/bigint/rag.computer/server/store"
)

const (
	reapEvery    = 60 * time.Second
	stalledError = "Ingestion stopped responding."
)

func (w *Worker) Lead(ctx context.Context) {
	for {
		w.reap(ctx)
		if !sleep(ctx, reapEvery) {
			return
		}
	}
}

func (w *Worker) reap(ctx context.Context) {
	requeued, err := w.requeueExpired(ctx)
	if err != nil && ctx.Err() == nil {
		slog.Warn("ingest: couldn't requeue expired leases", "error", err.Error())
	}
	failed, err := w.failExhausted(ctx)
	if err != nil && ctx.Err() == nil {
		slog.Warn("ingest: couldn't fail exhausted documents", "error", err.Error())
	}
	elements, err := w.reapElements(ctx)
	if err != nil && ctx.Err() == nil {
		slog.Warn("ingest: couldn't reap stuck enrichment", "error", err.Error())
	}
	if requeued > 0 {
		slog.Info("ingest: requeued documents whose lease expired", "documents", requeued)
		w.wakeEveryone(ctx)
	}
	if failed > 0 {
		slog.Warn("ingest: failed documents that stopped responding too often", "documents", failed)
	}
	if elements > 0 {
		slog.Warn("ingest: failed enrichment that stopped responding too often", "elements", elements)
	}
}

func (w *Worker) requeueExpired(ctx context.Context) (int, error) {
	rows, err := w.core.Store.WritePool().Query(ctx, `UPDATE documents
SET status = 'pending', lease_until = NULL, run_after = now(),
    progress = jsonb_build_object('document_id', id::text, 'collection_name', progress->>'collection_name',
        'step', 'queued', 'status', 'pending', 'message', 'Requeued after the worker stopped responding',
        'progress', 0, 'detail', '{}'::jsonb),
    updated_at = $2
WHERE status = 'processing' AND attempts < $1 AND (lease_until IS NULL OR lease_until < now())
RETURNING id, collection_id`, MaxAttempts, store.Now())
	if err != nil {
		return 0, err
	}
	return w.announce(rows, false)
}

func (w *Worker) failExhausted(ctx context.Context) (int, error) {
	rows, err := w.core.Store.WritePool().Query(ctx, `UPDATE documents
SET status = 'failed', lease_until = NULL, error_message = $2,
    progress = jsonb_build_object('document_id', id::text, 'collection_name', progress->>'collection_name',
        'step', 'failed', 'status', 'failed', 'message', $2::text, 'progress', 0,
        'detail', jsonb_build_object('attempts', attempts)),
    updated_at = $3
WHERE status = 'processing' AND attempts >= $1 AND (lease_until IS NULL OR lease_until < now())
RETURNING id, collection_id`, MaxAttempts, stalledError, store.Now())
	if err != nil {
		return 0, err
	}
	return w.announce(rows, true)
}

func (w *Worker) announce(rows pgx.Rows, terminal bool) (int, error) {
	type pair struct{ document, collection uuid.UUID }
	found, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (pair, error) {
		var p pair
		err := row.Scan(&p.document, &p.collection)
		return p, err
	})
	if err != nil {
		return 0, err
	}
	topics := map[hub.Topic]struct{}{}
	for _, p := range found {
		topics[hub.TopicDocument(p.document)] = struct{}{}
		topics[hub.TopicCollection(p.collection)] = struct{}{}
	}
	if terminal && len(found) > 0 {
		topics[hub.TopicCollections] = struct{}{}
	}
	if len(topics) > 0 {
		w.core.Live.Changed(hub.Sorted(topics)...)
	}
	return len(found), nil
}

func (w *Worker) reapElements(ctx context.Context) (int, error) {
	tag, err := w.core.Store.WritePool().Exec(ctx, `UPDATE document_elements
SET enrichment_status = 'failed', enrichment_error = $2, enrichment_lease_until = NULL, updated_at = $3
WHERE enrichment_status = 'pending' AND enrichment_attempts >= $1 AND enrichment_lease_until < now()`,
		enrichMaxAttempts, stalledError, store.Now())
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}
