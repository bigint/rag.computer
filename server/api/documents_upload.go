package api

import (
	"context"
	"net/http"
	"slices"

	"github.com/google/uuid"

	"github.com/bigint/rag.computer/server/audit"
	"github.com/bigint/rag.computer/server/auth"
	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/settings"
	"github.com/bigint/rag.computer/server/store"
)

const uploadMaxBatchFiles = 100

var docErrNoEmbedding = httpapi.ErrMessage(http.StatusBadRequest, "This collection has no embedding model set up.")

func docEmbeddingReady(c *catalog.Collection) error {
	if c.EmbeddingPresetID == nil && (c.EmbeddingProvider == "" || c.EmbeddingModel == "") {
		return docErrNoEmbedding
	}
	return nil
}

func (s *AppState) uploadScope(r *http.Request) (*auth.Principal, *catalog.Collection, error) {
	p, c, err := s.docScope(r, docScopeUpload)
	if err != nil {
		return nil, nil, err
	}
	if err := docEmbeddingReady(c); err != nil {
		return nil, nil, err
	}
	return p, c, nil
}

func (s *AppState) handleUploadDocument(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, c, err := s.uploadScope(r)
	if err != nil {
		return err
	}
	upload, err := uploadReadForm(w, r, uploadLimits{
		fileField: "file",
		maxFileMB: s.Core.Settings.Int(ctx, settings.MaxUploadSizeMB),
		maxFiles:  1,
	})
	if err != nil {
		return err
	}
	defer upload.cleanup()
	if len(upload.files) == 0 {
		return form.Invalid("file", "is required")
	}
	metadata, err := docMetadata(p, c, docParseFormMetadata(upload.field("metadata")))
	if err != nil {
		return err
	}
	docs, err := s.uploadPersist(ctx, c, upload.files, metadata, "Queued for ingestion.",
		func(ctx context.Context, tx store.Tx, rows []documentRow) error {
			doc := rows[0]
			return audit.Record(ctx, tx, audit.ActorFrom(r), "document.upload", "document", doc.ID.String(),
				map[string]any{"collection": c.Name, "filename": doc.Filename, "size": doc.FileSize})
		})
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusCreated, docs[0])
}

func (s *AppState) handleBatchUploadDocuments(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, c, err := s.uploadScope(r)
	if err != nil {
		return err
	}
	upload, err := uploadReadForm(w, r, uploadLimits{
		fileField: "files",
		maxFileMB: s.Core.Settings.Int(ctx, settings.MaxUploadSizeMB),
		maxFiles:  uploadMaxBatchFiles,
		batchMB:   s.Core.Settings.Int(ctx, settings.MaxBatchUploadSizeMB),
		batch:     true,
	})
	if err != nil {
		return err
	}
	defer upload.cleanup()
	if len(upload.files) == 0 {
		return form.Invalid("files", "is required")
	}
	metadata, err := docMetadata(p, c, docParseFormMetadata(upload.field("metadata")))
	if err != nil {
		return err
	}
	details := map[string]any{"collection": c.Name, "files": len(upload.files)}
	docs, err := s.uploadPersist(ctx, c, upload.files, metadata, "Queued for ingestion.",
		func(ctx context.Context, tx store.Tx, rows []documentRow) error {
			return audit.Record(ctx, tx, audit.ActorFrom(r), "document.batch_upload", "collection", c.ID.String(), details)
		})
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(docs, func(d model.Document) bool { return !d.Deduped }) {
		err := audit.RecordAlone(ctx, s.Core.Store, audit.ActorFrom(r), "document.batch_upload", "collection",
			c.ID.String(), details)
		if err != nil {
			return err
		}
	}
	total := len(docs)
	return httpapi.WriteJSON(w, http.StatusCreated, model.DocumentList{Documents: docs, Total: &total})
}

type docAudit func(ctx context.Context, tx store.Tx, rows []documentRow) error

func (s *AppState) uploadPersist(ctx context.Context, c *catalog.Collection, files []*uploadStaged, metadata map[string]any, message string, record docAudit) ([]model.Document, error) {
	db := s.Core.Store.Read()
	existing := map[string]*documentRow{}
	var fresh []*uploadStaged
	for _, file := range files {
		if _, seen := existing[file.Hash]; seen {
			continue
		}
		found, err := docFindByHash(ctx, db, c, file.Hash, metadata)
		if err != nil {
			return nil, err
		}
		existing[file.Hash] = found
		if found == nil {
			fresh = append(fresh, file)
		}
	}
	if err := s.docAdmit(ctx, db, len(fresh)); err != nil {
		return nil, err
	}

	planned := make([]docNew, 0, len(fresh))
	var keys []string
	for _, file := range fresh {
		id, err := uuid.NewV7()
		if err != nil {
			return nil, err
		}
		key := docStorageKey(c, id, file.Ext)
		if err := s.uploadStore(ctx, file, key); err != nil {
			s.uploadDrop(context.WithoutCancel(ctx), keys...)
			return nil, err
		}
		keys = append(keys, key)
		planned = append(planned, docNew{
			ID: id, CollectionID: c.ID, Filename: file.Filename, FileType: docFileType(file.Ext),
			FileSize: file.Size, FilePath: key, ContentHash: file.Hash, Metadata: metadata, Collection: c.Name, Message: message,
		})
	}
	inserted, err := s.docInsertAll(ctx, c, planned, record)
	if err != nil {
		s.uploadDrop(context.WithoutCancel(ctx), keys...)
		return nil, err
	}

	created := map[string]documentRow{}
	for _, row := range inserted {
		created[*row.ContentHash] = row
	}
	out := make([]model.Document, 0, len(files))
	for _, file := range files {
		if row, ok := created[file.Hash]; ok {
			out = append(out, row.response(c.Name))
			delete(created, file.Hash)
			existing[file.Hash] = &row
			continue
		}
		doc := existing[file.Hash].response(c.Name)
		doc.Deduped = true
		out = append(out, doc)
	}
	return out, nil
}

func (s *AppState) docInsertAll(ctx context.Context, c *catalog.Collection, planned []docNew, record docAudit) ([]documentRow, error) {
	if len(planned) == 0 {
		return nil, nil
	}
	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(context.Background())
	rows := make([]documentRow, 0, len(planned))
	ids := make([]uuid.UUID, 0, len(planned))
	for _, doc := range planned {
		row, err := docInsert(ctx, tx, doc)
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
		ids = append(ids, row.ID)
	}
	if err := docRecount(ctx, tx, c.ID); err != nil {
		return nil, err
	}
	if record != nil {
		if err := record(ctx, tx, rows); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	s.docChanged(c.ID, ids...)
	return rows, nil
}
