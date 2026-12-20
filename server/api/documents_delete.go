package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/audit"
	"github.com/bigint/rag.computer/server/auth"
	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/storage"
)

const docMsgStagedCleanup = "Staged file cleanup failed. Try deleting the document again."

var docErrStagedCleanup = httpapi.ErrUnavailable(docMsgStagedCleanup)

func (s *AppState) docDeleteStaged(ctx context.Context, key string) error {
	if key == "" {
		return nil
	}
	err := s.Core.Storage.Delete(ctx, key)
	if err == nil || errors.Is(err, storage.ErrNotFound) {
		return nil
	}
	docLog("delete staged file", err, "key", key)
	return docErrStagedCleanup
}

func (s *AppState) handleDeleteDocument(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	_, c, d, err := s.docInCollection(r, docScopeDelete)
	if err != nil {
		return err
	}
	if err := s.docDeleteStaged(ctx, d.FilePath); err != nil {
		return err
	}
	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	tag, err := tx.Exec(ctx, "DELETE FROM documents WHERE id = $1 AND collection_id = $2", d.ID, c.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return docErrNotFound
	}
	if err := docRecount(ctx, tx, c.ID); err != nil {
		return err
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "document.delete", "document", d.ID.String(),
		map[string]any{"collection": c.Name, "filename": d.Filename})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.docChanged(c.ID, d.ID)
	return httpapi.WriteJSON(w, http.StatusOK, model.Status{Status: "ok", Message: "Document deleted."})
}

func docBatchIDs(input model.DocumentIDs) ([]uuid.UUID, error) {
	ids, err := docParseIDs(input.DocumentIDs)
	if err != nil {
		return nil, err
	}
	seen := map[uuid.UUID]bool{}
	unique := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}
	return unique, nil
}

func (s *AppState) docBatchFind(ctx context.Context, p *auth.Principal, c *catalog.Collection, ids []uuid.UUID) (map[uuid.UUID]documentRow, error) {
	rows, err := s.Core.Store.Read().Query(ctx,
		"SELECT "+docColumns+" FROM documents WHERE collection_id = $1 AND id = ANY($2)", c.ID, ids)
	if err != nil {
		return nil, err
	}
	docs, err := docCollect(rows)
	if err != nil {
		return nil, err
	}
	found := make(map[uuid.UUID]documentRow, len(docs))
	for _, d := range docs {
		if tenantAllows(p, docTenantField(c), d.Metadata) {
			found[d.ID] = d
		}
	}
	return found, nil
}

func (s *AppState) handleBatchDeleteDocuments(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, c, err := s.docScope(r, docScopeDelete)
	if err != nil {
		return err
	}
	input, err := httpapi.ReadJSON[model.DocumentIDs](r)
	if err != nil {
		return err
	}
	ids, err := docBatchIDs(input)
	if err != nil {
		return err
	}
	found, err := s.docBatchFind(ctx, p, c, ids)
	if err != nil {
		return err
	}
	errs := []model.DocumentBatchError{}
	var doomed []uuid.UUID
	for _, id := range ids {
		d, ok := found[id]
		if !ok {
			errs = append(errs, model.DocumentBatchError{DocumentID: id.String(), Error: docErrNotFound.Message})
			continue
		}
		if err := s.docDeleteStaged(ctx, d.FilePath); err != nil {
			errs = append(errs, model.DocumentBatchError{DocumentID: id.String(), Error: docMsgStagedCleanup})
			continue
		}
		doomed = append(doomed, id)
	}

	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	rows, err := tx.Query(ctx, "DELETE FROM documents WHERE collection_id = $1 AND id = ANY($2) RETURNING id", c.ID, doomed)
	if err != nil {
		return err
	}
	deleted, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	if err := docRecount(ctx, tx, c.ID); err != nil {
		return err
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "document.batch_delete", "collection", c.ID.String(),
		map[string]any{"collection": c.Name, "deleted": len(deleted), "errors": len(errs)})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.docChanged(c.ID, deleted...)
	return httpapi.WriteJSON(w, http.StatusOK, model.DocumentBatchDelete{Status: "ok", Deleted: len(deleted), Errors: errs})
}
