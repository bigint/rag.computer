package cleanup

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/core"
	"github.com/bigint/rag.computer/server/storage"
	"github.com/bigint/rag.computer/server/store"
)

const (
	terminalGrace = 24 * time.Hour
	terminalBatch = 500
)

func sweepStaged(ctx context.Context, c *core.Core) {
	cleared, err := clearTerminalFiles(ctx, c)
	if err != nil && ctx.Err() == nil {
		slog.Warn("cleanup: couldn't clear staged files of finished documents", "error", err.Error())
	}
	if cleared > 0 {
		slog.Info("cleanup: cleared staged files of finished documents", "deleted", cleared)
	}
	keep, err := referencedKeys(ctx, c.Store)
	if err != nil {
		if ctx.Err() == nil {
			slog.Warn("cleanup: couldn't list referenced staged files", "error", err.Error())
		}
		return
	}
	orphans, err := c.Storage.SweepOrphans(ctx, keep)
	if err != nil && ctx.Err() == nil {
		slog.Warn("cleanup: couldn't sweep orphan staged files", "deleted", orphans, "error", err.Error())
		return
	}
	if orphans > 0 {
		slog.Info("cleanup: deleted orphan staged files", "deleted", orphans)
	}
}

func clearTerminalFiles(ctx context.Context, c *core.Core) (int, error) {
	tx, err := c.Store.Write(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(context.Background())
	rows, err := tx.Query(ctx, `WITH picked AS (
    SELECT id, file_path FROM documents
    WHERE file_path <> '' AND status IN ('ready', 'failed') AND updated_at < $1
    ORDER BY updated_at LIMIT $2
    FOR UPDATE SKIP LOCKED)
UPDATE documents SET file_path = '' FROM picked WHERE documents.id = picked.id
RETURNING documents.id, picked.file_path`,
		store.Now().Add(-terminalGrace), terminalBatch)
	if err != nil {
		return 0, err
	}
	var (
		ids  []uuid.UUID
		keys []string
		id   uuid.UUID
		key  string
	)
	_, err = pgx.ForEachRow(rows, []any{&id, &key}, func() error {
		ids = append(ids, id)
		keys = append(keys, key)
		return nil
	})
	if err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, nil
	}
	_, err = tx.Exec(ctx, "UPDATE upload_session_items SET storage_key = NULL WHERE document_id = ANY($1)", ids)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	deleted := 0
	for _, key := range keys {
		err := c.Storage.Delete(ctx, key)
		switch {
		case err == nil, errors.Is(err, storage.ErrNotFound):
			deleted++
		case ctx.Err() != nil:
			return deleted, ctx.Err()
		default:
			slog.Warn("cleanup: couldn't delete a staged file; the orphan sweep will retry", "key", key, "error", err.Error())
		}
	}
	return deleted, nil
}

func referencedKeys(ctx context.Context, st *store.Store) (func(string) bool, error) {
	referenced := map[string]bool{}
	active := map[string]bool{}
	rows, err := st.Read().Query(ctx, `SELECT file_path FROM documents WHERE file_path <> ''
UNION SELECT storage_key FROM upload_session_items WHERE storage_key IS NOT NULL AND storage_key <> ''
UNION SELECT asset_path FROM document_elements WHERE asset_path IS NOT NULL AND asset_path <> ''`)
	if err != nil {
		return nil, err
	}
	var key string
	_, err = pgx.ForEachRow(rows, []any{&key}, func() error {
		referenced[strings.Trim(key, "/")] = true
		return nil
	})
	if err != nil {
		return nil, err
	}
	rows, err = st.Read().Query(ctx,
		"SELECT collection_id, id FROM documents WHERE status IN ('pending', 'processing')")
	if err != nil {
		return nil, err
	}
	var collectionID, documentID uuid.UUID
	_, err = pgx.ForEachRow(rows, []any{&collectionID, &documentID}, func() error {
		active[storage.CollectionPrefix(collectionID.String())+documentID.String()] = true
		return nil
	})
	if err != nil {
		return nil, err
	}
	return func(key string) bool {
		if referenced[key] {
			return true
		}
		collection, rest, ok := strings.Cut(key, "/")
		if !ok {
			return false
		}
		document := rest
		if cut := strings.IndexAny(rest, "./"); cut >= 0 {
			document = rest[:cut]
		}
		return active[collection+"/"+document]
	}, nil
}
