package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/ingest"
	"github.com/bigint/rag.computer/server/settings"
	"github.com/bigint/rag.computer/server/storage"
	"github.com/bigint/rag.computer/server/store"
)

var docErrQueueFull = &httpapi.Error{
	Status:     http.StatusServiceUnavailable,
	Code:       "queue_full",
	Message:    "The ingestion queue is full; try again in a moment.",
	RetryAfter: 30 * time.Second,
}

func (s *AppState) docAdmit(ctx context.Context, db store.DB, adding int) error {
	if adding <= 0 {
		return nil
	}
	var queued int
	err := db.QueryRow(ctx, "SELECT count(*) FROM documents WHERE status IN ('pending', 'processing')").Scan(&queued)
	if err != nil {
		return err
	}
	if queued+adding > s.Core.Settings.Int(ctx, settings.QueueMaxDepth) {
		return docErrQueueFull
	}
	return nil
}

type docNew struct {
	ID           uuid.UUID
	CollectionID uuid.UUID
	Filename     string
	FileType     string
	FileSize     int64
	FilePath     string
	ContentHash  string
	Metadata     map[string]any
	Collection   string
	Message      string
}

func docInsert(ctx context.Context, tx store.Tx, d docNew) (documentRow, error) {
	now := store.Now()
	row, err := docScan(tx.QueryRow(ctx,
		`INSERT INTO documents (id, collection_id, filename, file_type, file_size, file_path, content_hash, metadata,
                       status, progress, attempts, run_after, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'pending', $9, 0, $10, $10, $10)
RETURNING `+docColumns,
		d.ID, d.CollectionID, d.Filename, d.FileType, d.FileSize, d.FilePath, d.ContentHash, d.Metadata,
		ingest.Queued(d.ID, d.Collection, d.Message), now))
	if err != nil {
		return documentRow{}, err
	}
	return row, ingest.Notify(ctx, tx)
}

func docFindByHash(ctx context.Context, db store.DB, c *catalog.Collection, hash string, metadata map[string]any) (*documentRow, error) {
	sql := "SELECT " + docColumns + " FROM documents WHERE collection_id = $1 AND content_hash = $2"
	args := []any{c.ID, hash}
	if field := docTenantField(c); field != "" {
		sql += " AND metadata @> $3"
		args = append(args, map[string]any{field: metadata[field]})
	}
	sql += " ORDER BY created_at, id LIMIT 1"
	row, err := docScan(db.QueryRow(ctx, sql, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (s *AppState) uploadStore(ctx context.Context, staged *uploadStaged, key string) error {
	file, err := os.Open(staged.Path)
	if err != nil {
		return err
	}
	defer file.Close()
	_, _, err = s.Core.Storage.Put(ctx, key, file)
	return err
}

func (s *AppState) uploadDrop(ctx context.Context, keys ...string) {
	for _, key := range keys {
		if key == "" {
			continue
		}
		if err := s.Core.Storage.Delete(ctx, key); err != nil && !errors.Is(err, storage.ErrNotFound) {
			docLog("delete staged file", err, "key", key)
		}
	}
}

func docStorageKey(c *catalog.Collection, id uuid.UUID, ext string) string {
	return storage.Key(c.ID.String(), id.String(), ext)
}

func docFileType(ext string) string {
	if len(ext) > 0 && ext[0] == '.' {
		return ext[1:]
	}
	return ext
}

func docLog(action string, err error, args ...any) {
	slog.Warn(action+" failed", append([]any{"error", err.Error()}, args...)...)
}
