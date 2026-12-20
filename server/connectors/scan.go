package connectors

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/convert"
	"github.com/bigint/rag.computer/server/settings"
	"github.com/bigint/rag.computer/server/store"
	"github.com/bigint/rag.computer/server/webhooks"
)

const (
	deleteSafetyMinTracked = 10
	deleteBatch            = 200
)

type manifest struct {
	id             uuid.UUID
	documentID     uuid.UUID
	remoteID       string
	remoteChecksum *string
	remoteVersion  *string
	contentHash    *string
	documentStatus *string
	filePath       *string
}

func (m *manifest) signature() string {
	if m.remoteChecksum != nil && *m.remoteChecksum != "" {
		return *m.remoteChecksum
	}
	return deref(m.remoteVersion)
}

func (m *manifest) documentUsable() bool {
	return m.documentStatus != nil && *m.documentStatus != "failed"
}

func remoteUnchanged(m *manifest, r remote) bool {
	if m == nil || !m.documentUsable() {
		return false
	}
	signature := deref(r.version)
	return signature != "" && m.signature() != "" && signature == m.signature()
}

func downloadUnchanged(m *manifest, d *downloaded) bool {
	if remoteUnchanged(m, d.remote) {
		return true
	}
	return m.contentHash != nil && *m.contentHash != "" && *m.contentHash == d.hash
}

func (s *Service) manifests(ctx context.Context, source uuid.UUID, ids []string) (map[string]*manifest, error) {
	rows, err := s.core.Store.Read().Query(ctx,
		`SELECT m.id, m.document_id, m.remote_id, m.remote_checksum, m.remote_version, m.content_hash,
                d.status, d.file_path
         FROM connector_documents m LEFT JOIN documents d ON d.id = m.document_id
         WHERE m.source_id = $1 AND m.remote_id = ANY ($2)`, source, ids)
	if err != nil {
		return nil, err
	}
	found, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*manifest, error) {
		var m manifest
		err := row.Scan(&m.id, &m.documentID, &m.remoteID, &m.remoteChecksum, &m.remoteVersion, &m.contentHash,
			&m.documentStatus, &m.filePath)
		return &m, err
	})
	if err != nil {
		return nil, err
	}
	byRemote := make(map[string]*manifest, len(found))
	for _, m := range found {
		byRemote[m.remoteID] = m
	}
	return byRemote, nil
}

func (s *Service) syncPage(ctx context.Context, r *run, page []remote) error {
	r.counts.found += len(page)
	ids := make([]string, len(page))
	for i, item := range page {
		ids[i] = item.id
	}
	known, err := s.manifests(ctx, r.source.ID, ids)
	if err != nil {
		return err
	}
	width := max(1, s.core.Settings.Int(ctx, settings.ConnectorDownloadConc))
	limit := s.maxBytes(ctx)
	for start := 0; start < len(page); start += width {
		batch := page[start:min(start+width, len(page))]
		if err := s.syncBatch(ctx, r, batch, known, limit); err != nil {
			return err
		}
		processed := r.counts.processed()
		message := fmt.Sprintf("Synced %d of %d remote files", processed, r.counts.found)
		if err := r.saveProgress(ctx, s.core.Store.WritePool(), "syncing", message, processed, r.counts.found); err != nil {
			return err
		}
	}
	_, err = s.core.Store.WritePool().Exec(ctx,
		`UPDATE connector_documents SET last_seen_job_id = $3, updated_at = $4
         WHERE source_id = $1 AND remote_id = ANY ($2)`, r.source.ID, ids, r.job.ID, store.Now())
	if err != nil {
		return err
	}
	s.changed(r)
	return nil
}

type fetched struct {
	file *downloaded
	err  error
}

func (s *Service) syncBatch(ctx context.Context, r *run, batch []remote, known map[string]*manifest, limit int64) error {
	results := make([]fetched, len(batch))
	var wg sync.WaitGroup
	for i, item := range batch {
		if remoteUnchanged(known[item.id], item) {
			continue
		}
		wg.Go(func() {
			file, err := download(ctx, r.client, r.config, item, limit)
			results[i] = fetched{file: file, err: err}
		})
	}
	wg.Wait()
	defer func() {
		for _, result := range results {
			if result.file != nil {
				result.file.discard()
			}
		}
	}()
	for i, item := range batch {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		m := known[item.id]
		if remoteUnchanged(m, item) {
			if err := s.touchManifest(ctx, m, item); err != nil {
				return err
			}
			r.counts.skipped++
			continue
		}
		err := results[i].err
		if err == nil {
			err = s.syncFile(ctx, r, m, results[i].file)
		}
		if err == nil {
			continue
		}
		if errors.Is(err, errQueueFull) || ctx.Err() != nil {
			return err
		}
		r.counts.fail(item.id, item.name, fileError(err))
		slog.Warn("connectors: file sync failed", "source", r.source.ID, "remote", item.id, "error", err.Error())
	}
	return nil
}

func fileError(err error) string {
	var invalid *convert.InvalidUploadError
	if errors.As(err, &invalid) {
		return invalid.Message
	}
	var public *Error
	if errors.As(err, &public) {
		return public.Message
	}
	return webhooks.Sanitize(err.Error())
}

func (s *Service) touchManifest(ctx context.Context, m *manifest, r remote) error {
	_, err := s.core.Store.WritePool().Exec(ctx,
		`UPDATE connector_documents SET remote_name = $2, remote_version = $3, remote_modified_time = $4,
                web_url = $5, status = 'active', updated_at = $6
         WHERE id = $1`, m.id, r.name, r.version, r.modified, r.id, store.Now())
	return err
}

func (s *Service) prune(ctx context.Context, r *run) (int, error) {
	var tracked, missing int
	err := s.core.Store.Read().QueryRow(ctx,
		`SELECT count(*), count(*) FILTER (WHERE last_seen_job_id IS DISTINCT FROM $2)
         FROM connector_documents WHERE source_id = $1`, r.source.ID, r.job.ID).Scan(&tracked, &missing)
	if err != nil {
		return 0, err
	}
	maxPercent := s.core.Settings.Int(ctx, settings.ConnectorMaxDeletePct)
	if missing > 0 && tracked >= deleteSafetyMinTracked && missing*100 > tracked*maxPercent {
		return 0, &Error{Message: fmt.Sprintf(
			"Refusing to remove %d of %d tracked files (over the %d%% safety limit); check the source and sync again.",
			missing, tracked, maxPercent)}
	}
	writes := s.core.Store.WritePool()
	if err := r.saveProgress(ctx, writes, "removing", "Checking for removed remote objects", 0, missing); err != nil {
		return 0, err
	}
	removed := 0
	for {
		paths, err := s.pruneBatch(ctx, r)
		if err != nil {
			return 0, err
		}
		if len(paths) == 0 {
			break
		}
		s.RemoveFiles(ctx, paths)
		removed += len(paths)
		r.counts.deleted += len(paths)
		message := fmt.Sprintf("Removed %d of %d missing remote files", removed, missing)
		if err := r.saveProgress(ctx, writes, "removing", message, removed, missing); err != nil {
			return 0, err
		}
	}
	return missing, nil
}

func (s *Service) pruneBatch(ctx context.Context, r *run) ([]string, error) {
	rows, err := s.core.Store.WritePool().Query(ctx,
		`DELETE FROM documents
         WHERE id IN (SELECT document_id FROM connector_documents
                      WHERE source_id = $1 AND last_seen_job_id IS DISTINCT FROM $2
                      LIMIT $3)
         RETURNING file_path`, r.source.ID, r.job.ID, deleteBatch)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}
