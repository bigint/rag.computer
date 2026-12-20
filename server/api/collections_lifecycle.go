package api

import (
	"context"
	"fmt"
	"net/http"

	"github.com/bigint/rag.computer/server/audit"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/store"
)

func (s *AppState) handleDeleteCollection(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, err := requireScope(r, "collection:delete")
	if err != nil {
		return err
	}
	if err := forbidPinned(p); err != nil {
		return err
	}
	name := r.PathValue("name")
	if err := enforceCollectionPin(p, name); err != nil {
		return err
	}
	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	c, err := collectionLock(ctx, tx, name)
	if err != nil {
		return err
	}
	if err := s.Vectors.Drop(ctx, tx, c.VectorTable); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "DELETE FROM collections WHERE id = $1", c.ID); err != nil {
		return err
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "collection.delete", "collection", c.ID.String(),
		map[string]any{"name": name})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.collectionRemoveStaged(ctx, c.ID)
	s.collectionChanged(c.ID)
	s.collectionEmit(ctx, "collection.deleted", name, map[string]any{"collection_id": c.ID.String(), "name": name})
	return httpapi.WriteJSON(w, http.StatusOK, model.Status{Status: "ok", Message: fmt.Sprintf("Collection '%s' deleted.", name)})
}

func (s *AppState) handleTruncateCollection(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, err := requireScope(r, "collection:delete")
	if err != nil {
		return err
	}
	name := r.PathValue("name")
	if err := enforceCollectionPin(p, name); err != nil {
		return err
	}
	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	c, err := collectionLock(ctx, tx, name)
	if err != nil {
		return err
	}
	if err := s.Vectors.Truncate(ctx, tx, c.VectorTable); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "DELETE FROM documents WHERE collection_id = $1", c.ID); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, "UPDATE collections SET document_count = 0, updated_at = $2 WHERE id = $1", c.ID, store.Now())
	if err != nil {
		return err
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "collection.truncate", "collection", c.ID.String(),
		map[string]any{"name": name})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.collectionRemoveStaged(ctx, c.ID)
	s.collectionChanged(c.ID)
	s.collectionEmit(ctx, "collection.truncated", name, map[string]any{"collection_id": c.ID.String(), "name": name})
	return httpapi.WriteJSON(w, http.StatusOK, model.Status{Status: "ok", Message: fmt.Sprintf("Collection '%s' truncated.", name)})
}

func (s *AppState) handleCollectionStats(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, err := requireScope(r, "collection:read")
	if err != nil {
		return err
	}
	name := r.PathValue("name")
	if err := enforceCollectionPin(p, name); err != nil {
		return err
	}
	db := s.Core.Store.Read()
	c, err := collectionLoad(ctx, db, name)
	if err != nil {
		return err
	}
	out := model.CollectionStats{Collection: name}
	var ready, pending, processing, failed int64
	err = db.QueryRow(ctx,
		`SELECT count(*), COALESCE(sum(chunk_count), 0)::bigint, COALESCE(sum(token_count), 0)::bigint,
                COALESCE(sum(file_size), 0)::bigint,
                count(*) FILTER (WHERE status = 'ready'), count(*) FILTER (WHERE status = 'pending'),
                count(*) FILTER (WHERE status = 'processing'), count(*) FILTER (WHERE status = 'failed')
         FROM documents WHERE collection_id = $1`, c.ID).
		Scan(&out.DocumentCount, &out.TotalChunks, &out.TotalTokens, &out.TotalSizeBytes,
			&ready, &pending, &processing, &failed)
	if err != nil {
		return err
	}
	out.StatusCounts = map[string]int64{"ready": ready, "pending": pending, "processing": processing, "failed": failed}
	stats, err := s.Vectors.Stats(ctx, c)
	if err != nil {
		return err
	}
	out.Vectors = model.VectorTableStats{Rows: stats.Rows, TableBytes: stats.TableBytes, Index: model.VectorIndex(stats.Index)}
	return httpapi.WriteJSON(w, http.StatusOK, out)
}
