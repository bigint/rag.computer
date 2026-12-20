package ingest

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/hub"
	"github.com/bigint/rag.computer/server/store"
)

const finishWithin = time.Minute

func (w *Worker) finish(parent context.Context, r *reporter, col *catalog.Collection, result outcome, err error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), finishWithin)
	defer cancel()
	j := r.job
	switch {
	case err == nil:
		err = w.succeed(ctx, r, col, result)
		if errors.Is(err, errCancelled) {
			w.cancelled(ctx, r, col)
			return
		}
	case errors.Is(err, errCancelled):
		w.cancelled(ctx, r, col)
		return
	case parent.Err() != nil:
		w.release(ctx, r)
		return
	case !isPermanent(err) && j.attempt < MaxAttempts:
		err = w.retry(ctx, r, col, err)
	default:
		err = w.fail(ctx, r, col, err)
	}
	if errors.Is(err, errCancelled) {
		w.cancelled(ctx, r, col)
		return
	}
	if err != nil {
		slog.Error("ingest: couldn't record a document's outcome", "document_id", j.idText(), "error", err.Error())
	}
}

func (w *Worker) succeed(ctx context.Context, r *reporter, col *catalog.Collection, result outcome) error {
	j := r.job
	var partial *string
	if result.chunks < result.expected {
		message := fmt.Sprintf("Partial: %d/%d chunks embedded", result.chunks, result.expected)
		partial = &message
	}
	seconds := result.elapsed.Seconds()
	done := r.progress(StepComplete, "complete", fmt.Sprintf("Done — %d chunks in %.1fs", result.chunks, seconds), 1,
		map[string]any{"chunks": result.chunks, "elapsed": roundTo(seconds, 2)})
	err := w.execOwned(ctx, w.core.Store.WritePool(), j, `status = 'ready', chunk_count = $3, token_count = $4,
multimodal_element_count = $5, error_message = $6, lease_until = NULL, progress = $7, updated_at = $8`,
		result.chunks, result.tokens, result.elements, partial, done, store.Now())
	if err != nil {
		return err
	}
	w.dropStaged(ctx, j)
	w.core.Live.Changed(append(r.topics, hub.TopicCollections)...)
	if result.enrich > 0 {
		w.wakeEveryone(ctx)
	}
	slog.Info("ingest: document is ready", "document_id", j.idText(), "collection", col.Name,
		"chunks", result.chunks, "elapsed", result.elapsed.Round(time.Millisecond).String())
	return nil
}

func (w *Worker) retry(ctx context.Context, r *reporter, col *catalog.Collection, cause error) error {
	j := r.job
	message := sanitize(publicMessage(cause))
	w.dropVectors(ctx, col, j)
	delay := retryDelay(j.attempt, randomJitter())
	seconds := roundTo(delay.Seconds(), 1)
	waiting := r.progress(StepRetrying, "processing",
		fmt.Sprintf("Attempt %d failed, retrying in %.1fs", j.attempt, seconds), 0,
		map[string]any{"error": message, "attempt": j.attempt, "delay": seconds})
	err := w.execOwned(ctx, w.core.Store.WritePool(), j, `status = 'pending', lease_until = NULL,
run_after = now() + make_interval(secs => $3), error_message = $4, progress = $5, updated_at = $6`,
		delay.Seconds(), fmt.Sprintf("Attempt %d failed: %s Retrying...", j.attempt, message), waiting, store.Now())
	if err != nil {
		return err
	}
	r.changed()
	slog.Warn("ingest: document failed, retrying", "document_id", j.idText(), "attempt", j.attempt,
		"retrying_in", delay.Round(time.Millisecond).String(), "error", cause.Error())
	return nil
}

func (w *Worker) fail(ctx context.Context, r *reporter, col *catalog.Collection, cause error) error {
	j := r.job
	message := sanitize(publicMessage(cause))
	w.dropVectors(ctx, col, j)
	failed := r.progress(StepFailed, "failed", message, 0, map[string]any{"attempts": j.attempt})
	err := w.execOwned(ctx, w.core.Store.WritePool(), j, `status = 'failed', lease_until = NULL, error_message = $3,
progress = $4, updated_at = $5`, message, failed, store.Now())
	if err != nil {
		return err
	}
	w.dropStaged(ctx, j)
	w.core.Live.Changed(append(r.topics, hub.TopicCollections)...)
	slog.Error("ingest: document failed", "document_id", j.idText(), "attempts", j.attempt,
		"permanent", isPermanent(cause), "error", cause.Error())
	return nil
}

func (w *Worker) release(ctx context.Context, r *reporter) {
	j := r.job
	queued := Queued(j.id, r.collection, "Queued for ingestion")
	err := w.execOwned(ctx, w.core.Store.WritePool(), j, `status = 'pending', lease_until = NULL, run_after = now(),
attempts = GREATEST(attempts - 1, 0), progress = $3, updated_at = $4`, queued, store.Now())
	if err != nil && !errors.Is(err, errCancelled) {
		slog.Warn("ingest: couldn't hand a document back", "document_id", j.idText(), "error", err.Error())
		return
	}
	r.changed()
}

func (w *Worker) cancelled(ctx context.Context, r *reporter, col *catalog.Collection) {
	j := r.job
	var status string
	err := w.core.Store.WritePool().QueryRow(ctx, "SELECT status FROM documents WHERE id = $1", j.id).Scan(&status)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
	case err != nil:
		slog.Warn("ingest: couldn't check a cancelled document", "document_id", j.idText(), "error", err.Error())
	case status == "failed":
		w.dropVectors(ctx, col, j)
		w.dropStaged(ctx, j)
	}
	r.changed()
	slog.Info("ingest: dropped a document that changed while it was processing", "document_id", j.idText())
}

func (w *Worker) dropVectors(ctx context.Context, col *catalog.Collection, j *job) {
	if col == nil {
		return
	}
	if err := w.vectors.DeleteDocument(ctx, w.core.Store.WritePool(), col, j.idText()); err != nil {
		slog.Warn("ingest: couldn't delete a document's vectors", "document_id", j.idText(), "error", err.Error())
	}
}

func (w *Worker) dropStaged(ctx context.Context, j *job) {
	if err := w.core.Storage.Delete(ctx, stagedKey(j)); err != nil {
		slog.Warn("ingest: couldn't delete a staged file", "document_id", j.idText(), "error", err.Error())
	}
}

func (w *Worker) wakeEveryone(ctx context.Context) {
	w.bell.ring()
	if err := Notify(ctx, w.core.Store.WritePool()); err != nil {
		slog.Warn("ingest: couldn't notify other workers", "error", err.Error())
	}
}
