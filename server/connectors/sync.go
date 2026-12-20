package connectors

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/hub"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/settings"
	"github.com/bigint/rag.computer/server/store"
	"github.com/bigint/rag.computer/server/webhooks"
)

const (
	syncWorkers    = 2
	pollEvery      = 5 * time.Second
	heartbeatEvery = time.Minute
	leaseFor       = 5 * time.Minute
	finishTimeout  = 30 * time.Second
)

const (
	partialFailure = "Some S3 objects failed to sync"
	queueFullNote  = "Ingestion queue full; remaining files will sync on the next run."
	cancelledNote  = "Sync cancelled"
)

var errQueueFull = errors.New("connectors: the ingestion queue is full")

type run struct {
	job        model.ConnectorSyncJob
	source     Source
	collection *catalog.Collection
	config     S3Config
	client     *s3.Client
	counts     counters
}

func (s *Service) Run(ctx context.Context) {
	wake, err := s.core.Store.Listen(ctx, Channel)
	if err != nil {
		slog.Warn("connectors: couldn't listen for sync jobs; polling instead", "error", err.Error())
	}
	signals := make(chan struct{}, syncWorkers)
	done := make(chan struct{})
	for range syncWorkers {
		go func() {
			defer func() { done <- struct{}{} }()
			s.work(ctx, signals)
		}()
	}
	for {
		select {
		case <-ctx.Done():
			for range syncWorkers {
				<-done
			}
			return
		case _, open := <-wake:
			if !open {
				wake = nil
				continue
			}
			for range syncWorkers {
				select {
				case signals <- struct{}{}:
				default:
				}
			}
		}
	}
}

func (s *Service) work(ctx context.Context, signals <-chan struct{}) {
	for {
		for ctx.Err() == nil {
			r, err := s.start(ctx)
			if err != nil {
				slog.Warn("connectors: couldn't start a sync job", "error", err.Error())
				break
			}
			if r == nil {
				break
			}
			s.sync(ctx, r)
		}
		timer := time.NewTimer(pollEvery)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-signals:
		case <-timer.C:
		}
		timer.Stop()
	}
}

func (s *Service) start(ctx context.Context) (*run, error) {
	tx, err := s.core.Store.Write(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(context.Background())
	now := store.Now()
	job, err := scanJob(tx.QueryRow(ctx,
		`UPDATE connector_sync_jobs SET status = 'running', started_at = $1, lease_until = $2, updated_at = $1
         WHERE id = (SELECT id FROM connector_sync_jobs
                     WHERE status = 'pending' AND source_id IS NOT NULL
                     ORDER BY created_at, id
                     FOR UPDATE SKIP LOCKED LIMIT 1)
         RETURNING `+jobColumns, now, now.Add(leaseFor)))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	source, err := scanSource(tx.QueryRow(ctx,
		"SELECT "+sourceColumns+" FROM connector_sources WHERE id = $1 FOR UPDATE", job.SourceID))
	if errors.Is(err, ErrNoSource) {
		_, err = tx.Exec(ctx,
			`UPDATE connector_sync_jobs SET status = 'failed', error_message = 'The source is gone.',
                    completed_at = $2, updated_at = $2 WHERE id = $1`, job.ID, now)
		if err != nil {
			return nil, err
		}
		return nil, tx.Commit(ctx)
	}
	if err != nil {
		return nil, err
	}
	collection, err := catalog.ByID(ctx, tx, source.CollectionID)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx,
		"UPDATE connector_sources SET status = 'syncing', last_error = NULL, updated_at = $2 WHERE id = $1",
		source.ID, now); err != nil {
		return nil, err
	}
	r := &run{job: job, source: source, collection: collection, config: source.Config()}
	if err := r.saveProgress(ctx, tx, "authenticating", "Connecting to source", 0, 0); err != nil {
		return nil, err
	}
	err = s.hooks.Emit(ctx, tx, string(model.EventConnectorSyncStarted), source.CollectionName, map[string]any{
		"provider":   source.Provider,
		"source_id":  source.ID.String(),
		"job_id":     job.ID.String(),
		"trigger":    string(job.Trigger),
		"collection": source.CollectionName,
		"status":     string(model.SyncRunning),
	})
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	s.changed(r)
	return r, nil
}

func (s *Service) changed(r *run) {
	s.core.Live.Changed(hub.TopicConnectors, hub.TopicCollection(r.collection.ID), hub.TopicCollections)
}

func (r *run) saveProgress(ctx context.Context, db store.DB, phase, message string, processed, total int) error {
	r.job.Details["errors"] = r.counts.errorList()
	r.job.Details["progress"] = progressDetails(phase, message, r.counts, processed, total)
	now := store.Now()
	_, err := db.Exec(ctx,
		`UPDATE connector_sync_jobs SET total_found = $2, total_created = $3, total_updated = $4, total_skipped = $5,
                total_deleted = $6, total_failed = $7, details = $8, updated_at = $9, lease_until = $10
         WHERE id = $1`,
		r.job.ID, r.counts.found, r.counts.created, r.counts.updated, r.counts.skipped, r.counts.deleted,
		r.counts.failed, r.job.Details, now, now.Add(leaseFor))
	return err
}

func (s *Service) heartbeat(ctx context.Context, r *run) {
	ticker := time.NewTicker(heartbeatEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			now := store.Now()
			_, err := s.core.Store.WritePool().Exec(ctx,
				`UPDATE connector_sync_jobs SET updated_at = $2, lease_until = $3
                 WHERE id = $1 AND status = 'running'`, r.job.ID, now, now.Add(leaseFor))
			if err != nil && ctx.Err() == nil {
				slog.Warn("connectors: couldn't renew a sync lease", "job", r.job.ID, "error", err.Error())
			}
		}
	}
}

func (s *Service) sync(ctx context.Context, r *run) {
	beat, stop := context.WithCancel(ctx)
	defer stop()
	go s.heartbeat(beat, r)

	missing, err := s.scanAndPrune(ctx, r)
	finish, cancel := context.WithTimeout(context.Background(), finishTimeout)
	defer cancel()
	switch {
	case err == nil:
		err = s.finalize(finish, r, missing)
	case errors.Is(err, errQueueFull):
		slog.Info("connectors: sync deferred because the ingestion queue is full", "job", r.job.ID)
		err = s.postpone(finish, r)
	case ctx.Err() != nil:
		err = s.fail(finish, r, cancelledNote)
	default:
		slog.Warn("connectors: sync failed", "job", r.job.ID, "source", r.source.ID, "error", err.Error())
		err = s.fail(finish, r, failureMessage(err))
	}
	if err != nil {
		slog.Error("connectors: couldn't record the end of a sync", "job", r.job.ID, "error", err.Error())
	}
	s.changed(r)
}

func failureMessage(err error) string {
	var public *Error
	if errors.As(err, &public) {
		return public.Message
	}
	if message := webhooks.Sanitize(err.Error()); message != "" {
		return message
	}
	return "Sync failed"
}

func (s *Service) scanAndPrune(ctx context.Context, r *run) (int, error) {
	if err := r.saveProgress(ctx, s.core.Store.WritePool(), "scanning", "Scanning remote objects", 0, 0); err != nil {
		return 0, err
	}
	creds, err := s.Credentials(ctx, s.core.Store.Read(), r.source.ID)
	if err != nil {
		return 0, err
	}
	r.client = newClient(r.config, creds, false)
	err = listPages(ctx, r.client, r.config, func(page []remote) error { return s.syncPage(ctx, r, page) })
	if err != nil {
		return 0, err
	}
	return s.prune(ctx, r)
}

func (r *run) webhookData(status model.ConnectorSyncStatus, message *string) map[string]any {
	counts := r.counts.counts()
	counts["found"] = r.counts.found
	var errorMessage any
	if message != nil {
		errorMessage = *message
	}
	return map[string]any{
		"provider":      r.source.Provider,
		"source_id":     r.source.ID.String(),
		"job_id":        r.job.ID.String(),
		"trigger":       string(r.job.Trigger),
		"collection":    r.source.CollectionName,
		"status":        string(status),
		"error_message": errorMessage,
		"counts":        counts,
	}
}

func (s *Service) end(ctx context.Context, r *run, status model.ConnectorSyncStatus, message *string, sourceStatus model.ConnectorSourceStatus, phase, note string, processed, total int, event model.WebhookEvent) error {
	tx, err := s.core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	completed := store.Now()
	if err := r.saveProgress(ctx, tx, phase, note, processed, total); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE connector_sync_jobs SET status = $2, error_message = $3, completed_at = $4, lease_until = NULL
         WHERE id = $1`, r.job.ID, string(status), message, completed); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE connector_sources SET status = $2, last_sync_at = $3, next_sync_at = $4, last_error = $5,
                updated_at = $3
         WHERE id = $1`, r.source.ID, string(sourceStatus), completed, r.source.nextSync(&completed),
		message); err != nil {
		return err
	}
	if err := recount(ctx, tx, r.collection.ID); err != nil {
		return err
	}
	if event != "" {
		err := s.hooks.Emit(ctx, tx, string(event), r.source.CollectionName, r.webhookData(status, message))
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *Service) finalize(ctx context.Context, r *run, missing int) error {
	processed, total := r.counts.found+r.counts.deleted, r.counts.found+missing
	if r.counts.failed == 0 {
		slog.Info("connectors: sync complete", "job", r.job.ID, "source", r.source.ID, "found", r.counts.found,
			"created", r.counts.created, "updated", r.counts.updated, "skipped", r.counts.skipped,
			"deleted", r.counts.deleted)
		return s.end(ctx, r, model.SyncComplete, nil, model.SourceIdle, "complete",
			"S3 sync complete. Documents queued for ingestion.", processed, total, model.EventConnectorSyncComplete)
	}
	message := partialFailure
	return s.end(ctx, r, model.SyncFailed, &message, model.SourceError, "failed", partialFailure,
		processed, total, model.EventConnectorSyncFailed)
}

func (s *Service) fail(ctx context.Context, r *run, message string) error {
	return s.end(ctx, r, model.SyncFailed, &message, model.SourceError, "failed", message, 0, 0,
		model.EventConnectorSyncFailed)
}

func (s *Service) postpone(ctx context.Context, r *run) error {
	return s.end(ctx, r, model.SyncComplete, nil, model.SourceIdle, "complete", queueFullNote, 0, 0, "")
}

func (s *Service) queueFull(ctx context.Context) error {
	var depth int
	err := s.core.Store.Read().QueryRow(ctx,
		"SELECT count(*) FROM documents WHERE status IN ('pending', 'processing')").Scan(&depth)
	if err != nil {
		return err
	}
	if depth >= s.core.Settings.Int(ctx, settings.QueueMaxDepth) {
		return errQueueFull
	}
	return nil
}

func (s *Service) maxBytes(ctx context.Context) int64 {
	return int64(s.core.Settings.Int(ctx, settings.MaxUploadSizeMB)) << 20
}
