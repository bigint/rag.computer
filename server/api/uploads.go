package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/audit"
	"github.com/bigint/rag.computer/server/auth"
	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/hub"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/settings"
	"github.com/bigint/rag.computer/server/store"
)

const (
	uploadRecentItems        = 20
	uploadMsgCanceled        = "Upload session canceled."
	uploadMsgDocumentDeleted = "Document deleted."
	uploadItemQueued         = "queued"
	uploadItemIngesting      = "ingesting"
	uploadItemComplete       = "complete"
	uploadItemFailed         = "failed"
	uploadItemCanceled       = "canceled"
	uploadSessionColumns     = `id, collection_id, collection_name, status, total_files, total_bytes, closed_at, metadata,
created_at, updated_at`
)

var (
	uploadErrNoSession = httpapi.ErrNotFound("upload session")
	uploadErrClosed    = httpapi.ErrMessage(http.StatusConflict, "Upload session is closed.")
	uploadErrCanceled  = httpapi.ErrMessage(http.StatusConflict, "Upload session is canceled.")
)

func (s *AppState) uploadsRoutes() httpapi.Routes {
	return httpapi.Routes{
		{Pattern: "POST /v1/collections/{name}/upload-sessions", Handler: s.handleCreateUploadSession},
		{Pattern: "GET /v1/collections/{name}/upload-sessions/{id}", Handler: s.handleGetUploadSession},
		{Pattern: "POST /v1/collections/{name}/upload-sessions/{id}/files", Handler: s.handleUploadSessionFile},
		{Pattern: "POST /v1/collections/{name}/upload-sessions/{id}/complete", Handler: s.handleCompleteUploadSession},
		{Pattern: "POST /v1/collections/{name}/upload-sessions/{id}/cancel", Handler: s.handleCancelUploadSession},
	}
}

type uploadSessionRow struct {
	ID             uuid.UUID
	CollectionID   uuid.UUID
	CollectionName string
	Status         string
	TotalFiles     int
	TotalBytes     int64
	ClosedAt       *time.Time
	Metadata       map[string]any
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func uploadScanSession(row pgx.Row) (uploadSessionRow, error) {
	var u uploadSessionRow
	err := row.Scan(&u.ID, &u.CollectionID, &u.CollectionName, &u.Status, &u.TotalFiles, &u.TotalBytes, &u.ClosedAt,
		&u.Metadata, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return uploadSessionRow{}, uploadErrNoSession
	}
	if u.Metadata == nil {
		u.Metadata = map[string]any{}
	}
	return u, err
}

type uploadItemRow struct {
	model.UploadSessionItem
	ItemStatus    string
	ItemError     *string
	DocumentState *model.DocumentStatus
	DocumentError *string
}

func (i uploadItemRow) deletedDocument() bool {
	return i.DocumentID == nil && i.DocumentState == nil
}

func (i uploadItemRow) effective() string {
	switch {
	case i.ItemStatus == uploadItemFailed || i.ItemStatus == uploadItemCanceled:
		return i.ItemStatus
	case i.deletedDocument():
		return uploadItemCanceled
	case i.DocumentState == nil:
		return uploadItemQueued
	}
	switch *i.DocumentState {
	case model.DocumentReady:
		return uploadItemComplete
	case model.DocumentFailed:
		return uploadItemFailed
	case model.DocumentProcessing:
		return uploadItemIngesting
	}
	return uploadItemQueued
}

func (i uploadItemRow) response() model.UploadSessionItem {
	out := i.UploadSessionItem
	out.Status = i.effective()
	out.DocumentStatus = i.DocumentState
	out.ErrorMessage = i.ItemError
	if out.ErrorMessage == nil {
		out.ErrorMessage = i.DocumentError
	}
	if out.Status == uploadItemCanceled && i.deletedDocument() && out.ErrorMessage == nil {
		message := uploadMsgDocumentDeleted
		out.ErrorMessage = &message
	}
	return out
}

const uploadItemQuery = `SELECT i.id, i.client_item_id, i.document_id, i.filename, i.file_type, i.file_size,
       i.content_hash, i.status, i.error_message, i.created_at, i.updated_at, d.status, d.error_message
FROM upload_session_items i LEFT JOIN documents d ON d.id = i.document_id
WHERE i.session_id = $1
ORDER BY CASE
    WHEN d.status IN ('pending', 'processing') THEN 0
    WHEN d.status = 'failed' THEN 1
    WHEN i.status IN ('failed', 'canceled') THEN 1
    ELSE 2
END, i.updated_at DESC`

func uploadItems(ctx context.Context, db store.DB, sessionID uuid.UUID) ([]uploadItemRow, error) {
	rows, err := db.Query(ctx, uploadItemQuery, sessionID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (uploadItemRow, error) {
		var i uploadItemRow
		err := row.Scan(&i.ID, &i.ClientItemID, &i.DocumentID, &i.Filename, &i.FileType, &i.FileSize, &i.ContentHash,
			&i.ItemStatus, &i.ItemError, &i.CreatedAt, &i.UpdatedAt, &i.DocumentState, &i.DocumentError)
		return i, err
	})
}

type uploadCounts struct {
	uploaded, queued, processing, completed, failed, canceled int
}

func uploadCountItems(items []uploadItemRow) uploadCounts {
	counts := uploadCounts{uploaded: len(items)}
	for _, item := range items {
		switch item.effective() {
		case uploadItemQueued:
			counts.queued++
		case uploadItemIngesting:
			counts.processing++
		case uploadItemComplete:
			counts.completed++
		case uploadItemFailed:
			counts.failed++
		case uploadItemCanceled:
			counts.canceled++
		}
	}
	return counts
}

func uploadSessionStatusOf(u uploadSessionRow, counts uploadCounts) string {
	switch {
	case u.Status == uploadItemCanceled:
		return uploadItemCanceled
	case counts.uploaded < u.TotalFiles && counts.uploaded > 0:
		return "uploading"
	case counts.uploaded < u.TotalFiles:
		return "preparing"
	case counts.queued+counts.processing > 0:
		return uploadItemIngesting
	case counts.completed == 0 && counts.failed+counts.canceled > 0:
		return uploadItemFailed
	}
	return uploadItemComplete
}

func uploadTerminal(status string) bool {
	return status == uploadItemComplete || status == uploadItemFailed || status == uploadItemCanceled
}

func uploadOwner(p *auth.Principal) *uuid.UUID {
	return p.UserID
}

func uploadFindSession(ctx context.Context, db store.DB, p *auth.Principal, c *catalog.Collection, raw string, lock bool) (uploadSessionRow, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uploadSessionRow{}, uploadErrNoSession
	}
	sql := "SELECT " + uploadSessionColumns + ` FROM upload_sessions
WHERE id = $1 AND collection_id = $2 AND created_by IS NOT DISTINCT FROM $3`
	if lock {
		sql += " FOR UPDATE"
	}
	return uploadScanSession(db.QueryRow(ctx, sql, id, c.ID, uploadOwner(p)))
}

func uploadSessionResponse(ctx context.Context, tx store.Tx, u uploadSessionRow) (model.UploadSession, error) {
	items, err := uploadItems(ctx, tx, u.ID)
	if err != nil {
		return model.UploadSession{}, err
	}
	now := store.Now()
	for index, item := range items {
		if item.ItemStatus == uploadItemQueued && item.deletedDocument() {
			_, err := tx.Exec(ctx, `UPDATE upload_session_items
SET status = 'canceled', error_message = COALESCE(error_message, $2), updated_at = $3 WHERE id = $1`,
				item.ID, uploadMsgDocumentDeleted, now)
			if err != nil {
				return model.UploadSession{}, err
			}
			items[index].ItemStatus = uploadItemCanceled
			if item.ItemError == nil {
				message := uploadMsgDocumentDeleted
				items[index].ItemError = &message
			}
		}
	}
	counts := uploadCountItems(items)
	status := uploadSessionStatusOf(u, counts)
	closedAt := u.ClosedAt
	if uploadTerminal(status) && closedAt == nil {
		closedAt = &now
	}
	err = tx.QueryRow(ctx, `UPDATE upload_sessions
SET status = $2, uploaded_files = $3, queued_files = $4, completed_files = $5, failed_files = $6,
    canceled_files = $7, closed_at = $8, updated_at = $9
WHERE id = $1 AND (status, uploaded_files, queued_files, completed_files, failed_files, canceled_files, closed_at)
    IS DISTINCT FROM ($2, $3, $4, $5, $6, $7, $8)
RETURNING updated_at`, u.ID, status, counts.uploaded, counts.queued, counts.completed, counts.failed,
		counts.canceled, closedAt, now).Scan(&u.UpdatedAt)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return model.UploadSession{}, err
	}
	recent := make([]model.UploadSessionItem, 0, min(len(items), uploadRecentItems))
	for _, item := range items[:min(len(items), uploadRecentItems)] {
		recent = append(recent, item.response())
	}
	return model.UploadSession{
		ID:              u.ID,
		CollectionID:    u.CollectionID,
		CollectionName:  u.CollectionName,
		Status:          status,
		TotalFiles:      u.TotalFiles,
		TotalBytes:      u.TotalBytes,
		UploadedFiles:   counts.uploaded,
		QueuedFiles:     counts.queued,
		ProcessingFiles: counts.processing,
		CompletedFiles:  counts.completed,
		FailedFiles:     counts.failed,
		CanceledFiles:   counts.canceled,
		ActiveFiles:     counts.queued + counts.processing,
		RecentItems:     recent,
		Metadata:        u.Metadata,
		CreatedAt:       u.CreatedAt,
		UpdatedAt:       u.UpdatedAt,
		ClosedAt:        closedAt,
	}, nil
}

func (s *AppState) handleCreateUploadSession(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, c, err := s.uploadScope(r)
	if err != nil {
		return err
	}
	input, err := httpapi.ReadJSON[model.UploadSessionInput](r)
	if err != nil {
		return err
	}
	var invalid form.FieldErrors
	if input.TotalFiles < 1 {
		invalid.Add("total_files", "must be at least 1")
	}
	if input.TotalBytes < 0 {
		invalid.Add("total_bytes", "must be at least 0")
	}
	if err := invalid.Err(); err != nil {
		return err
	}
	maxFiles := s.Core.Settings.Int(ctx, settings.MaxUploadSessionFiles)
	if input.TotalFiles > maxFiles {
		return httpapi.ErrMessage(http.StatusBadRequest, fmt.Sprintf("Maximum %d files per upload session.", maxFiles))
	}
	maxMB := s.Core.Settings.Int(ctx, settings.MaxUploadSessionSizeMB)
	if input.TotalBytes > int64(maxMB)*uploadMegabyte {
		return httpapi.ErrMessage(http.StatusRequestEntityTooLarge,
			fmt.Sprintf("Upload session too large. Max size: %dMB.", maxMB))
	}
	metadata, err := docMetadata(p, c, input.Metadata)
	if err != nil {
		return err
	}

	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	now := store.Now()
	u, err := uploadScanSession(tx.QueryRow(ctx, `INSERT INTO upload_sessions
    (collection_id, collection_name, total_files, total_bytes, created_by, metadata, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $7)
RETURNING `+uploadSessionColumns, c.ID, c.Name, input.TotalFiles, input.TotalBytes, p.UserID, metadata, now))
	if err != nil {
		return err
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "upload_session.create", "collection", c.ID.String(),
		map[string]any{"collection": c.Name, "total_files": input.TotalFiles, "total_bytes": input.TotalBytes})
	if err != nil {
		return err
	}
	out, err := uploadSessionResponse(ctx, tx, u)
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusCreated, out)
}

func (s *AppState) withUploadSession(r *http.Request, scope string, work func(ctx context.Context, tx store.Tx, p *auth.Principal, c *catalog.Collection, u uploadSessionRow) (any, error)) (any, error) {
	ctx := r.Context()
	p, c, err := s.docScope(r, scope)
	if err != nil {
		return nil, err
	}
	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(context.Background())
	u, err := uploadFindSession(ctx, tx, p, c, r.PathValue("id"), true)
	if err != nil {
		return nil, err
	}
	out, err := work(ctx, tx, p, c, u)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	s.Core.Live.Changed(hub.TopicCollection(c.ID))
	return out, nil
}

func (s *AppState) handleGetUploadSession(w http.ResponseWriter, r *http.Request) error {
	out, err := s.withUploadSession(r, docScopeRead,
		func(ctx context.Context, tx store.Tx, _ *auth.Principal, _ *catalog.Collection, u uploadSessionRow) (any, error) {
			return uploadSessionResponse(ctx, tx, u)
		})
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, out)
}

func (s *AppState) handleCompleteUploadSession(w http.ResponseWriter, r *http.Request) error {
	out, err := s.withUploadSession(r, docScopeUpload,
		func(ctx context.Context, tx store.Tx, _ *auth.Principal, c *catalog.Collection, u uploadSessionRow) (any, error) {
			if u.Status == uploadItemCanceled {
				return nil, uploadErrCanceled
			}
			if u.ClosedAt == nil {
				now := store.Now()
				if _, err := tx.Exec(ctx, "UPDATE upload_sessions SET closed_at = $2, updated_at = $2 WHERE id = $1", u.ID, now); err != nil {
					return nil, err
				}
				u.ClosedAt, u.UpdatedAt = &now, now
			}
			err := audit.Record(ctx, tx, audit.ActorFrom(r), "upload_session.complete", "upload_session", u.ID.String(),
				map[string]any{"collection": c.Name})
			if err != nil {
				return nil, err
			}
			return uploadSessionResponse(ctx, tx, u)
		})
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, out)
}

func (s *AppState) handleCancelUploadSession(w http.ResponseWriter, r *http.Request) error {
	_, err := s.withUploadSession(r, docScopeDelete,
		func(ctx context.Context, tx store.Tx, _ *auth.Principal, c *catalog.Collection, u uploadSessionRow) (any, error) {
			return nil, s.cancelUploadSession(ctx, r, tx, c, u)
		})
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, model.Status{Status: "ok", Message: uploadMsgCanceled})
}

func (s *AppState) cancelUploadSession(ctx context.Context, r *http.Request, tx store.Tx, c *catalog.Collection, u uploadSessionRow) error {
	items, err := uploadItems(ctx, tx, u.ID)
	if err != nil {
		return err
	}
	now := store.Now()
	documents := 0
	for _, item := range items {
		if item.DocumentID != nil {
			documents++
		}
		state := item.effective()
		if state == uploadItemQueued && item.DocumentID != nil {
			if err := s.uploadFailPendingDocument(ctx, tx, *item.DocumentID, now); err != nil {
				return err
			}
		}
		if state == uploadItemQueued || state == uploadItemIngesting {
			_, err := tx.Exec(ctx, `UPDATE upload_session_items
SET status = 'canceled', error_message = $2, storage_key = NULL, updated_at = $3 WHERE id = $1`,
				item.ID, uploadMsgCanceled, now)
			if err != nil {
				return err
			}
		}
	}
	_, err = tx.Exec(ctx, `UPDATE upload_sessions
SET status = 'canceled', closed_at = COALESCE(closed_at, $2), updated_at = $2 WHERE id = $1`, u.ID, now)
	if err != nil {
		return err
	}
	return audit.Record(ctx, tx, audit.ActorFrom(r), "upload_session.cancel", "upload_session", u.ID.String(),
		map[string]any{"collection": c.Name, "documents": documents})
}

func (s *AppState) uploadFailPendingDocument(ctx context.Context, tx store.Tx, id uuid.UUID, now time.Time) error {
	var path string
	err := tx.QueryRow(ctx, "SELECT file_path FROM documents WHERE id = $1 AND status = 'pending' FOR UPDATE", id).Scan(&path)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if s.docDeleteStaged(ctx, path) == nil {
		path = ""
	}
	_, err = tx.Exec(ctx, `UPDATE documents
SET status = 'failed', error_message = $2, file_path = $3, lease_until = NULL, updated_at = $4 WHERE id = $1`,
		id, uploadMsgCanceled, path, now)
	return err
}
