package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/audit"
	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/hub"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/settings"
	"github.com/bigint/rag.computer/server/store"
)

var uploadErrFull = httpapi.ErrMessage(http.StatusBadRequest, "Upload session file count is already complete.")

type uploadAttempt struct {
	ctx     context.Context
	r       *http.Request
	tx      store.Tx
	c       *catalog.Collection
	session uploadSessionRow
	file    *uploadStaged
	key     string
	topics  []hub.Topic
}

func (s *AppState) handleUploadSessionFile(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, c, err := s.uploadScope(r)
	if err != nil {
		return err
	}
	upload, err := uploadReadForm(w, r, uploadLimits{
		fileField:   "file",
		maxFileMB:   s.Core.Settings.Int(ctx, settings.MaxUploadSizeMB),
		maxFiles:    1,
		keepProblem: true,
	})
	if err != nil {
		return err
	}
	defer upload.cleanup()
	if len(upload.files) == 0 {
		return form.Invalid("file", "is required")
	}

	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	u, err := uploadFindSession(ctx, tx, p, c, r.PathValue("id"), true)
	if err != nil {
		return err
	}
	if uploadTerminal(u.Status) {
		return uploadErrClosed
	}
	key := upload.field("client_item_id")
	if key == "" {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		key = id.String()
	}
	attempt := &uploadAttempt{ctx: ctx, r: r, tx: tx, c: c, session: u, file: upload.files[0], key: key,
		topics: []hub.Topic{hub.TopicCollection(c.ID)}}
	itemID, err := s.placeUploadItem(attempt)
	if err != nil {
		return err
	}
	item, err := uploadItemByID(ctx, tx, itemID)
	if err != nil {
		return err
	}
	session, err := uploadSessionResponse(ctx, tx, u)
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.Core.Live.Changed(attempt.topics...)
	return httpapi.WriteJSON(w, http.StatusCreated, model.UploadSessionFile{Item: item.response(), Session: session})
}

func (s *AppState) placeUploadItem(a *uploadAttempt) (uuid.UUID, error) {
	ctx, tx := a.ctx, a.tx
	var (
		existingID     uuid.UUID
		existingStatus string
		existingSize   int64
	)
	err := tx.QueryRow(ctx, `SELECT id, status, file_size FROM upload_session_items
WHERE session_id = $1 AND client_item_id = $2`, a.session.ID, a.key).Scan(&existingID, &existingStatus, &existingSize)
	found := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return uuid.UUID{}, err
	}
	if found && existingStatus != uploadItemFailed {
		return existingID, nil
	}
	var placed, usedBytes int64
	err = tx.QueryRow(ctx, `SELECT count(*), COALESCE(sum(file_size) FILTER (WHERE status <> 'failed'), 0)::bigint
FROM upload_session_items WHERE session_id = $1`, a.session.ID).Scan(&placed, &usedBytes)
	if err != nil {
		return uuid.UUID{}, err
	}
	if !found && placed >= int64(a.session.TotalFiles) {
		return uuid.UUID{}, uploadErrFull
	}
	problem := a.file.Problem
	if problem == "" {
		maxMB := s.Core.Settings.Int(ctx, settings.MaxUploadSessionSizeMB)
		if usedBytes-existingSize+a.file.Size > int64(maxMB)*uploadMegabyte {
			problem = fmt.Sprintf("Upload session too large. Max size: %dMB.", maxMB)
		}
	}
	if problem != "" {
		return upsertUploadItem(ctx, tx, a, uploadItemFailed, &problem)
	}
	itemID, err := upsertUploadItem(ctx, tx, a, uploadItemQueued, nil)
	if err != nil {
		return uuid.UUID{}, err
	}
	doc, problem, err := s.uploadSessionDocument(a)
	if err != nil {
		return uuid.UUID{}, err
	}
	if problem != "" {
		return upsertUploadItem(ctx, tx, a, uploadItemFailed, &problem)
	}
	status, message := uploadItemQueued, (*string)(nil)
	if doc.Status == model.DocumentFailed {
		status, message = uploadItemFailed, doc.ErrorMessage
	}
	_, err = tx.Exec(ctx, `UPDATE upload_session_items
SET document_id = $2, status = $3, error_message = $4, storage_key = NULL, updated_at = $5 WHERE id = $1`,
		itemID, doc.ID, status, message, store.Now())
	if err != nil {
		return uuid.UUID{}, err
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(a.r), "upload_session.file", "upload_session", a.session.ID.String(),
		map[string]any{"collection": a.c.Name, "filename": a.file.Filename, "size": a.file.Size})
	return itemID, err
}

func (s *AppState) uploadSessionDocument(a *uploadAttempt) (documentRow, string, error) {
	ctx, tx := a.ctx, a.tx
	existing, err := docFindByHash(ctx, tx, a.c, a.file.Hash, a.session.Metadata)
	if err != nil || existing != nil {
		return docDeref(existing), "", err
	}
	if err := s.docAdmit(ctx, tx, 1); err != nil {
		var queueFull *httpapi.Error
		if errors.As(err, &queueFull) {
			return documentRow{}, "upload failed: " + queueFull.Message, nil
		}
		return documentRow{}, "", err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return documentRow{}, "", err
	}
	key := docStorageKey(a.c, id, a.file.Ext)
	if err := s.uploadStore(ctx, a.file, key); err != nil {
		docLog("stage upload session file", err, "key", key)
		return documentRow{}, "upload failed: The file couldn't be stored.", nil
	}
	doc, err := docInsert(ctx, tx, docNew{
		ID: id, CollectionID: a.c.ID, Filename: a.file.Filename, FileType: docFileType(a.file.Ext),
		FileSize: a.file.Size, FilePath: key, ContentHash: a.file.Hash, Metadata: a.session.Metadata,
		Collection: a.c.Name, Message: "Queued from upload session.",
	})
	if err == nil {
		err = docRecount(ctx, tx, a.c.ID)
	}
	if err != nil {
		s.uploadDrop(context.WithoutCancel(ctx), key)
		return documentRow{}, "", err
	}
	a.topics = append(a.topics, hub.TopicCollections, hub.TopicDocument(id))
	return doc, "", nil
}

func docDeref(d *documentRow) documentRow {
	if d == nil {
		return documentRow{}
	}
	return *d
}

func upsertUploadItem(ctx context.Context, tx store.Tx, a *uploadAttempt, status string, message *string) (uuid.UUID, error) {
	var hash *string
	if a.file.Hash != "" {
		hash = &a.file.Hash
	}
	var id uuid.UUID
	err := tx.QueryRow(ctx, `INSERT INTO upload_session_items
    (session_id, client_item_id, filename, file_type, file_size, content_hash, status, error_message, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $9)
ON CONFLICT (session_id, client_item_id) DO UPDATE
SET filename = excluded.filename, file_type = excluded.file_type, file_size = excluded.file_size,
    content_hash = excluded.content_hash, status = excluded.status, error_message = excluded.error_message,
    updated_at = excluded.updated_at
RETURNING id`, a.session.ID, a.key, a.file.Filename, docFileType(a.file.Ext), a.file.Size, hash, status, message,
		store.Now()).Scan(&id)
	return id, err
}

func uploadItemByID(ctx context.Context, db store.DB, id uuid.UUID) (uploadItemRow, error) {
	var i uploadItemRow
	err := db.QueryRow(ctx, `SELECT i.id, i.client_item_id, i.document_id, i.filename, i.file_type, i.file_size,
       i.content_hash, i.status, i.error_message, i.created_at, i.updated_at, d.status, d.error_message
FROM upload_session_items i LEFT JOIN documents d ON d.id = i.document_id
WHERE i.id = $1`, id).Scan(&i.ID, &i.ClientItemID, &i.DocumentID, &i.Filename, &i.FileType, &i.FileSize,
		&i.ContentHash, &i.ItemStatus, &i.ItemError, &i.CreatedAt, &i.UpdatedAt, &i.DocumentState, &i.DocumentError)
	return i, err
}
