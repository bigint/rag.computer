package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/auth"
	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/hub"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/store"
)

const (
	docScopeRead   = "document:read"
	docScopeUpload = "document:upload"
	docScopeDelete = "document:delete"
	docBatchLimit  = 100
)

var docErrNotFound = httpapi.ErrNotFound("document")

const docColumns = `id, collection_id, filename, file_type, file_size, file_path, chunk_count,
multimodal_element_count, content_hash, status, error_message, metadata, progress, created_at, updated_at`

func (s *AppState) documentsRoutes() httpapi.Routes {
	return httpapi.Routes{
		{Pattern: "POST /v1/collections/{name}/documents", Handler: s.handleUploadDocument},
		{Pattern: "GET /v1/collections/{name}/documents", Handler: s.handleListDocuments},
		{Pattern: "POST /v1/collections/{name}/documents/batch/upload", Handler: s.handleBatchUploadDocuments},
		{Pattern: "POST /v1/collections/{name}/documents/batch/status", Handler: s.handleBatchDocumentStatus},
		{Pattern: "POST /v1/collections/{name}/documents/batch/get", Handler: s.handleBatchGetDocuments},
		{Pattern: "POST /v1/collections/{name}/documents/batch/delete", Handler: s.handleBatchDeleteDocuments},
		{Pattern: "POST /v1/collections/{name}/documents/batch/reprocess", Handler: s.handleBatchReprocessDocuments},
		{Pattern: "GET /v1/collections/{name}/documents/{id}", Handler: s.handleGetDocument},
		{Pattern: "DELETE /v1/collections/{name}/documents/{id}", Handler: s.handleDeleteDocument},
		{Pattern: "GET /v1/collections/{name}/documents/{id}/chunks", Handler: s.handleDocumentChunks},
		{Pattern: "GET /v1/collections/{name}/documents/{id}/elements", Handler: s.handleDocumentElements},
		{Pattern: "POST /v1/collections/{name}/documents/{id}/reprocess", Handler: s.handleReprocessDocument},
		{Pattern: "POST /v1/collections/{name}/documents/{id}/cancel", Handler: s.handleCancelDocument},
		{Pattern: "GET /v1/documents", Handler: s.handleListAllDocuments},
		{Pattern: "GET /v1/documents/{id}", Handler: s.handleGetDocumentAnywhere},
		{Pattern: "GET /v1/documents/{id}/chunks", Handler: s.handleDocumentChunksAnywhere},
	}
}

type documentRow struct {
	model.Document
	FilePath      string
	storedProcess docStoredProgress
}

type docStoredProgress struct {
	Step     string         `json:"step"`
	Status   string         `json:"status"`
	Message  string         `json:"message"`
	Progress float64        `json:"progress"`
	Detail   map[string]any `json:"detail"`
}

func docScan(row pgx.Row) (documentRow, error) {
	var d documentRow
	err := row.Scan(&d.ID, &d.CollectionID, &d.Filename, &d.FileType, &d.FileSize, &d.FilePath, &d.ChunkCount,
		&d.MultimodalElementCount, &d.ContentHash, &d.Status, &d.ErrorMessage, &d.Metadata, &d.storedProcess,
		&d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return documentRow{}, err
	}
	if d.Metadata == nil {
		d.Metadata = map[string]any{}
	}
	return d, nil
}

func docCollect(rows pgx.Rows) ([]documentRow, error) {
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (documentRow, error) {
		return docScan(row)
	})
}

func (d documentRow) response(collectionName string) model.Document {
	out := d.Document
	out.Progress = d.progress(collectionName)
	return out
}

func (d documentRow) terminal() bool {
	return d.Status == model.DocumentReady || d.Status == model.DocumentFailed
}

func (d documentRow) progress(collectionName string) model.DocumentProgress {
	stored := d.storedProcess
	storedTerminal := stored.Status == "complete" || stored.Status == "failed"
	if stored.Step == "" || (d.terminal() && !storedTerminal) {
		return d.fallbackProgress(collectionName)
	}
	detail := stored.Detail
	if detail == nil {
		detail = map[string]any{}
	}
	return model.DocumentProgress{
		DocumentID:     d.ID,
		CollectionName: collectionName,
		Step:           stored.Step,
		Status:         stored.Status,
		Message:        stored.Message,
		Progress:       min(max(stored.Progress, 0), 1),
		Detail:         detail,
	}
}

func (d documentRow) fallbackProgress(collectionName string) model.DocumentProgress {
	p := model.DocumentProgress{DocumentID: d.ID, CollectionName: collectionName, Detail: map[string]any{}}
	switch d.Status {
	case model.DocumentReady:
		p.Step, p.Status, p.Progress = "complete", "complete", 1
		p.Message = "Ready with " + strconv.Itoa(d.ChunkCount) + " chunks."
		p.Detail["chunks"] = d.ChunkCount
	case model.DocumentFailed:
		p.Step, p.Status = "failed", "failed"
		p.Message = "Ingestion failed."
		if d.ErrorMessage != nil && *d.ErrorMessage != "" {
			p.Message = *d.ErrorMessage
		}
	case model.DocumentProcessing:
		p.Step, p.Status, p.Progress, p.Message = "processing", "processing", 0.05, "Processing the document."
	default:
		p.Step, p.Status, p.Message = "queued", "pending", "Queued for ingestion."
	}
	return p
}

func (d documentRow) statusItem(collectionName string) model.DocumentStatusItem {
	return model.DocumentStatusItem{
		ID:                     d.ID,
		Status:                 d.Status,
		ErrorMessage:           d.ErrorMessage,
		ChunkCount:             d.ChunkCount,
		MultimodalElementCount: d.MultimodalElementCount,
		Progress:               d.progress(collectionName),
	}
}

func docResponses(rows []documentRow, collectionName string) []model.Document {
	out := make([]model.Document, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.response(collectionName))
	}
	return out
}

func (s *AppState) docCollection(ctx context.Context, p *auth.Principal, name string) (*catalog.Collection, error) {
	if err := enforceCollectionPin(p, name); err != nil {
		return nil, err
	}
	c, err := catalog.ByName(ctx, s.Core.Store.Read(), name)
	if errors.Is(err, catalog.ErrNotFound) {
		return nil, errNoCollection
	}
	return c, err
}

func (s *AppState) docScope(r *http.Request, scope string) (*auth.Principal, *catalog.Collection, error) {
	p, err := requireScope(r, scope)
	if err != nil {
		return nil, nil, err
	}
	c, err := s.docCollection(r.Context(), p, r.PathValue("name"))
	if err != nil {
		return nil, nil, err
	}
	return p, c, nil
}

func docTenantField(c *catalog.Collection) string {
	if c.TenantField == nil {
		return ""
	}
	return *c.TenantField
}

func docPathID(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return uuid.UUID{}, docErrNotFound
	}
	return id, nil
}

func docFind(ctx context.Context, db store.DB, p *auth.Principal, c *catalog.Collection, id uuid.UUID) (documentRow, error) {
	d, err := docScan(db.QueryRow(ctx,
		"SELECT "+docColumns+" FROM documents WHERE id = $1 AND collection_id = $2", id, c.ID))
	if errors.Is(err, pgx.ErrNoRows) {
		return documentRow{}, docErrNotFound
	}
	if err != nil {
		return documentRow{}, err
	}
	if !tenantAllows(p, docTenantField(c), d.Metadata) {
		return documentRow{}, docErrNotFound
	}
	return d, nil
}

func docParseIDs(raw []string) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, 0, len(raw))
	for _, text := range raw {
		id, err := uuid.Parse(text)
		if err != nil {
			return nil, docErrNotFound
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func docRecount(ctx context.Context, tx store.Tx, collectionID uuid.UUID) error {
	_, err := tx.Exec(ctx,
		"UPDATE collections SET document_count = (SELECT count(*) FROM documents WHERE collection_id = $1) WHERE id = $1",
		collectionID)
	return err
}

func (s *AppState) docChanged(collectionID uuid.UUID, documentIDs ...uuid.UUID) {
	topics := []hub.Topic{hub.TopicCollections, hub.TopicCollection(collectionID)}
	for _, id := range documentIDs {
		topics = append(topics, hub.TopicDocument(id))
	}
	s.Core.Live.Changed(topics...)
}
