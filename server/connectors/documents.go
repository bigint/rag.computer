package connectors

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/convert"
	"github.com/bigint/rag.computer/server/hub"
	"github.com/bigint/rag.computer/server/ingest"
	"github.com/bigint/rag.computer/server/storage"
	"github.com/bigint/rag.computer/server/store"
)

const remoteMimeType = "application/octet-stream"

const syncQueuedNote = "Queued by an S3 sync."

func (s *Service) syncFile(ctx context.Context, r *run, m *manifest, d *downloaded) error {
	if m != nil && m.documentUsable() && downloadUnchanged(m, d) {
		r.counts.skipped++
		return s.touchManifest(ctx, m, d.remote)
	}
	if err := convert.ValidateUpload(d.name, d.head, d.size); err != nil {
		return err
	}
	if err := convert.ValidateArchive(d.name, d.path); err != nil {
		return err
	}
	if err := s.queueFull(ctx); err != nil {
		return err
	}
	metadata := r.documentMetadata(d.remote)
	if m == nil || m.documentStatus == nil {
		if err := s.createDocument(ctx, r, d, metadata); err != nil {
			return err
		}
		r.counts.created++
		return nil
	}
	if err := s.replaceDocument(ctx, r, m, d, metadata); err != nil {
		return err
	}
	r.counts.updated++
	return nil
}

func (r *run) documentMetadata(item remote) map[string]any {
	var etag, modified any
	if item.version != nil {
		etag = *item.version
	}
	if item.modified != nil {
		modified = item.modified.UTC().Format(time.RFC3339Nano)
	}
	metadata := map[string]any{
		"source":    "s3",
		"connector": "s3",
		"s3": map[string]any{
			"bucket":        r.config.Bucket,
			"prefix":        r.config.Prefix,
			"key":           item.key,
			"etag":          etag,
			"size":          item.size,
			"modified_time": modified,
		},
	}
	if field := r.collection.TenantField; field != nil && *field != "" && r.source.TenantID != nil {
		metadata[*field] = *r.source.TenantID
	}
	return metadata
}

func (s *Service) stage(ctx context.Context, key string, d *downloaded) error {
	file, err := os.Open(d.path)
	if err != nil {
		return err
	}
	defer file.Close()
	_, _, err = s.core.Storage.Put(ctx, key, file)
	return err
}

func (s *Service) createDocument(ctx context.Context, r *run, d *downloaded, metadata map[string]any) error {
	id := uuid.Must(uuid.NewV7())
	key := storage.Key(r.collection.ID.String(), id.String(), d.ext)
	if err := s.stage(ctx, key, d); err != nil {
		return err
	}
	err := s.inTx(ctx, func(tx store.Tx) error {
		now := store.Now()
		if _, err := tx.Exec(ctx,
			`INSERT INTO documents (id, collection_id, filename, file_type, file_size, file_path, content_hash,
                                    status, metadata, progress, run_after, created_at, updated_at)
             VALUES ($1, $2, $3, $4, $5, $6, $7, 'pending', $8, $9, $10, $10, $10)`,
			id, r.collection.ID, d.name, strings.TrimPrefix(d.ext, "."), d.size, key, d.hash, metadata,
			ingest.Queued(id, r.collection.Name, syncQueuedNote), now); err != nil {
			return err
		}
		if err := saveManifest(ctx, tx, r.source.ID, id, d); err != nil {
			return err
		}
		return ingest.Notify(ctx, tx)
	})
	if err != nil {
		s.removeFile(context.Background(), key)
		return err
	}
	s.core.Live.Changed(hub.TopicDocument(id))
	return nil
}

func (s *Service) replaceDocument(ctx context.Context, r *run, m *manifest, d *downloaded, metadata map[string]any) error {
	key := storage.Key(r.collection.ID.String(), m.documentID.String(), d.ext)
	if err := s.stage(ctx, key, d); err != nil {
		return err
	}
	err := s.inTx(ctx, func(tx store.Tx) error {
		var exists bool
		err := tx.QueryRow(ctx, "SELECT true FROM documents WHERE id = $1 FOR UPDATE", m.documentID).Scan(&exists)
		if err != nil {
			return err
		}
		if err := s.vectors.DeleteDocument(ctx, tx, r.collection, m.documentID.String()); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM document_elements WHERE document_id = $1", m.documentID); err != nil {
			return err
		}
		now := store.Now()
		if _, err := tx.Exec(ctx,
			`UPDATE documents SET filename = $2, file_type = $3, file_size = $4, file_path = $5, content_hash = $6,
                    status = 'pending', chunk_count = 0, token_count = 0, multimodal_element_count = 0,
                    error_message = NULL, metadata = $7, progress = $8, attempts = 0, run_after = $9,
                    lease_until = NULL, updated_at = $9
             WHERE id = $1`,
			m.documentID, d.name, strings.TrimPrefix(d.ext, "."), d.size, key, d.hash, metadata,
			ingest.Queued(m.documentID, r.collection.Name, syncQueuedNote), now); err != nil {
			return err
		}
		if err := saveManifest(ctx, tx, r.source.ID, m.documentID, d); err != nil {
			return err
		}
		return ingest.Notify(ctx, tx)
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &Error{Message: "The synced document was removed while it was being replaced."}
		}
		return err
	}
	if m.filePath != nil && *m.filePath != "" && *m.filePath != key {
		s.removeFile(ctx, *m.filePath)
	}
	s.core.Live.Changed(hub.TopicDocument(m.documentID))
	return nil
}

func saveManifest(ctx context.Context, tx store.Tx, source, document uuid.UUID, d *downloaded) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO connector_documents (source_id, document_id, remote_id, remote_name, remote_mime_type,
                                          remote_version, remote_modified_time, content_hash, web_url, status,
                                          created_at, updated_at)
         VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $3, 'active', $9, $9)
         ON CONFLICT (source_id, remote_id) DO UPDATE SET
             document_id = EXCLUDED.document_id,
             remote_name = EXCLUDED.remote_name,
             remote_mime_type = EXCLUDED.remote_mime_type,
             remote_version = EXCLUDED.remote_version,
             remote_modified_time = EXCLUDED.remote_modified_time,
             content_hash = EXCLUDED.content_hash,
             web_url = EXCLUDED.web_url,
             status = 'active',
             updated_at = EXCLUDED.updated_at`,
		source, document, d.id, d.name, remoteMimeType, d.version, d.modified, d.hash, store.Now())
	return err
}

func (s *Service) inTx(ctx context.Context, work func(store.Tx) error) error {
	tx, err := s.core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	if err := work(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Service) removeFile(ctx context.Context, key string) {
	if key == "" {
		return
	}
	err := s.core.Storage.Delete(ctx, key)
	if err != nil && !errors.Is(err, storage.ErrNotFound) {
		slog.Warn("connectors: couldn't delete a staged file", "key", key, "error", err.Error())
	}
}
