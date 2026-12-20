package api

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"github.com/bigint/rag.computer/server/audit"
	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/ingest"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/store"
)

const (
	docMsgStillProcessing = "This document is being processed; wait for it to finish."
	docMsgFileGone        = "The original file is no longer stored; upload it again."
	docMsgNotRunning      = "This document isn't queued or processing."
	docMsgCanceled        = "Canceled."
)

func (s *AppState) docReprocessProblem(ctx context.Context, d documentRow) (string, error) {
	if d.Status == model.DocumentProcessing {
		return docMsgStillProcessing, nil
	}
	if d.FilePath == "" {
		return docMsgFileGone, nil
	}
	exists, err := s.Core.Storage.Exists(ctx, d.FilePath)
	if err != nil {
		return "", err
	}
	if !exists {
		return docMsgFileGone, nil
	}
	return "", nil
}

func (s *AppState) docRequeue(ctx context.Context, tx store.Tx, c *catalog.Collection, d documentRow) (bool, error) {
	if err := s.Vectors.DeleteDocument(ctx, tx, c, d.ID.String()); err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx, "DELETE FROM document_elements WHERE document_id = $1", d.ID); err != nil {
		return false, err
	}
	now := store.Now()
	tag, err := tx.Exec(ctx, `UPDATE documents
SET status = 'pending', attempts = 0, error_message = NULL, chunk_count = 0, token_count = 0,
    multimodal_element_count = 0, progress = $2, run_after = $3, lease_until = NULL, updated_at = $3
WHERE id = $1 AND status IN ('ready', 'failed')`,
		d.ID, ingest.Queued(d.ID, c.Name, "Queued for reprocessing."), now)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

func (s *AppState) handleReprocessDocument(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, c, d, err := s.docInCollection(r, docScopeUpload)
	if err != nil {
		return err
	}
	if d.Status == model.DocumentPending {
		return httpapi.WriteJSON(w, http.StatusOK, d.response(c.Name))
	}
	problem, err := s.docReprocessProblem(ctx, d)
	if err != nil {
		return err
	}
	if problem != "" {
		return httpapi.ErrMessage(http.StatusConflict, problem)
	}
	if err := s.docAdmit(ctx, s.Core.Store.Read(), 1); err != nil {
		return err
	}
	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	requeued, err := s.docRequeue(ctx, tx, c, d)
	if err != nil {
		return err
	}
	if !requeued {
		return httpapi.ErrMessage(http.StatusConflict, docMsgStillProcessing)
	}
	if err := ingest.Notify(ctx, tx); err != nil {
		return err
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "document.reprocess", "document", d.ID.String(),
		map[string]any{"collection": c.Name, "filename": d.Filename})
	if err != nil {
		return err
	}
	fresh, err := docFind(ctx, tx, p, c, d.ID)
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.docChanged(c.ID, d.ID)
	return httpapi.WriteJSON(w, http.StatusOK, fresh.response(c.Name))
}

func (s *AppState) handleBatchReprocessDocuments(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, c, ids, err := s.docReadBatch(r, docScopeUpload, "reprocess")
	if err != nil {
		return err
	}
	found, err := s.docBatchFind(ctx, p, c, ids)
	if err != nil {
		return err
	}
	errs := []model.DocumentBatchError{}
	var ready []documentRow
	for _, id := range ids {
		d, ok := found[id]
		if !ok {
			errs = append(errs, model.DocumentBatchError{DocumentID: id.String(), Error: docErrNotFound.Message})
			continue
		}
		if d.Status == model.DocumentPending {
			continue
		}
		problem, err := s.docReprocessProblem(ctx, d)
		if err != nil {
			return err
		}
		if problem != "" {
			errs = append(errs, model.DocumentBatchError{DocumentID: id.String(), Error: problem})
			continue
		}
		ready = append(ready, d)
	}
	if err := s.docAdmit(ctx, s.Core.Store.Read(), len(ready)); err != nil {
		return err
	}
	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	var queued []uuid.UUID
	for _, d := range ready {
		requeued, err := s.docRequeue(ctx, tx, c, d)
		if err != nil {
			return err
		}
		if !requeued {
			errs = append(errs, model.DocumentBatchError{DocumentID: d.ID.String(), Error: docMsgStillProcessing})
			continue
		}
		queued = append(queued, d.ID)
	}
	if len(queued) > 0 {
		if err := ingest.Notify(ctx, tx); err != nil {
			return err
		}
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "document.batch_reprocess", "collection", c.ID.String(),
		map[string]any{"collection": c.Name, "queued": len(queued), "errors": len(errs)})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.docChanged(c.ID, queued...)
	return httpapi.WriteJSON(w, http.StatusOK, model.DocumentBatchReprocess{Status: "ok", Queued: len(queued), Errors: errs})
}

func (s *AppState) handleCancelDocument(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, c, d, err := s.docInCollection(r, docScopeDelete)
	if err != nil {
		return err
	}
	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	progress := ingest.NewProgress(d.ID, c.Name, ingest.StepCancelled, "failed", docMsgCanceled, 0, nil)
	tag, err := tx.Exec(ctx, `UPDATE documents
SET status = 'failed', error_message = $2, lease_until = NULL, progress = $3, updated_at = $4
WHERE id = $1 AND status IN ('pending', 'processing')`, d.ID, docMsgCanceled, progress, store.Now())
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return httpapi.ErrMessage(http.StatusConflict, docMsgNotRunning)
	}
	if err := s.Vectors.DeleteDocument(ctx, tx, c, d.ID.String()); err != nil {
		return err
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "document.cancel", "document", d.ID.String(),
		map[string]any{"collection": c.Name, "filename": d.Filename})
	if err != nil {
		return err
	}
	fresh, err := docFind(ctx, tx, p, c, d.ID)
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.docChanged(c.ID, d.ID)
	return httpapi.WriteJSON(w, http.StatusOK, fresh.response(c.Name))
}
