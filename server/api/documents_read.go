package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/auth"
	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/store"
)

const (
	docChunksPageSize   = 50
	docElementsPageSize = 100
	docSubPageMaximum   = 1000
)

func (s *AppState) docInCollection(r *http.Request, scope string) (*auth.Principal, *catalog.Collection, documentRow, error) {
	p, c, err := s.docScope(r, scope)
	if err != nil {
		return nil, nil, documentRow{}, err
	}
	id, err := docPathID(r)
	if err != nil {
		return nil, nil, documentRow{}, err
	}
	d, err := docFind(r.Context(), s.Core.Store.Read(), p, c, id)
	if err != nil {
		return nil, nil, documentRow{}, err
	}
	return p, c, d, nil
}

func (s *AppState) docAnywhere(r *http.Request) (*catalog.Collection, documentRow, error) {
	ctx := r.Context()
	p, err := requireScope(r, docScopeRead)
	if err != nil {
		return nil, documentRow{}, err
	}
	id, err := docPathID(r)
	if err != nil {
		return nil, documentRow{}, err
	}
	db := s.Core.Store.Read()
	var collectionID uuid.UUID
	err = db.QueryRow(ctx, "SELECT collection_id FROM documents WHERE id = $1", id).Scan(&collectionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, documentRow{}, docErrNotFound
	}
	if err != nil {
		return nil, documentRow{}, err
	}
	c, err := catalog.ByID(ctx, db, collectionID)
	if errors.Is(err, catalog.ErrNotFound) {
		return nil, documentRow{}, docErrNotFound
	}
	if err != nil {
		return nil, documentRow{}, err
	}
	if p.Pinned() && p.Collection != c.Name {
		return nil, documentRow{}, docErrNotFound
	}
	d, err := docFind(ctx, db, p, c, id)
	if err != nil {
		return nil, documentRow{}, err
	}
	return c, d, nil
}

func (s *AppState) handleGetDocument(w http.ResponseWriter, r *http.Request) error {
	_, c, d, err := s.docInCollection(r, docScopeRead)
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, d.response(c.Name))
}

func (s *AppState) handleGetDocumentAnywhere(w http.ResponseWriter, r *http.Request) error {
	c, d, err := s.docAnywhere(r)
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, d.response(c.Name))
}

func (s *AppState) handleDocumentChunks(w http.ResponseWriter, r *http.Request) error {
	_, c, d, err := s.docInCollection(r, docScopeRead)
	if err != nil {
		return err
	}
	return s.docWriteChunks(w, r, c, d)
}

func (s *AppState) handleDocumentChunksAnywhere(w http.ResponseWriter, r *http.Request) error {
	c, d, err := s.docAnywhere(r)
	if err != nil {
		return err
	}
	return s.docWriteChunks(w, r, c, d)
}

func docReadLimitOffset(r *http.Request, defaultLimit int) (int, int, error) {
	query := r.URL.Query()
	var invalid form.FieldErrors
	limit, ok := httpapi.QueryInt(query, "limit", defaultLimit)
	if !ok || limit < 1 || limit > docSubPageMaximum {
		invalid.Add("limit", "must be a whole number from 1 to 1000")
	}
	offset, ok := httpapi.QueryInt(query, "offset", 0)
	if !ok || offset < 0 {
		invalid.Add("offset", "must be a whole number of at least 0")
	}
	return limit, offset, invalid.Err()
}

func (s *AppState) docWriteChunks(w http.ResponseWriter, r *http.Request, c *catalog.Collection, d documentRow) error {
	limit, offset, err := docReadLimitOffset(r, docChunksPageSize)
	if err != nil {
		return err
	}
	chunks, _, err := s.Vectors.Chunks(r.Context(), c, d.ID.String(), limit, offset)
	if err != nil {
		return err
	}
	out := make([]model.DocumentChunk, 0, len(chunks))
	for _, chunk := range chunks {
		out = append(out, model.DocumentChunk{
			ID: chunk.ID, DocumentID: chunk.DocumentID, Text: chunk.Text, ChunkIndex: chunk.ChunkIndex, Metadata: chunk.Metadata,
		})
	}
	return httpapi.WriteJSON(w, http.StatusOK, model.DocumentChunkList{Chunks: out, Total: d.ChunkCount})
}

const docElementColumns = `id, document_id, collection_id, element_index, kind, text, summary, caption, asset_path, page_no,
bbox, char_start, char_end, surrounding_context, metadata, enrichment_status, enrichment_error, created_at, updated_at`

func docScanElement(row pgx.CollectableRow) (model.DocumentElement, error) {
	var e model.DocumentElement
	err := row.Scan(&e.ID, &e.DocumentID, &e.CollectionID, &e.ElementIndex, &e.Kind, &e.Text, &e.Summary, &e.Caption,
		&e.AssetPath, &e.PageNo, &e.BBox, &e.CharStart, &e.CharEnd, &e.SurroundingContext, &e.Metadata,
		&e.EnrichmentStatus, &e.EnrichmentError, &e.CreatedAt, &e.UpdatedAt)
	if e.Metadata == nil {
		e.Metadata = map[string]any{}
	}
	return e, err
}

func (s *AppState) handleDocumentElements(w http.ResponseWriter, r *http.Request) error {
	_, c, d, err := s.docInCollection(r, docScopeRead)
	if err != nil {
		return err
	}
	limit, offset, err := docReadLimitOffset(r, docElementsPageSize)
	if err != nil {
		return err
	}
	elements, total, err := docListElements(r.Context(), s.Core.Store.Read(), c, d, limit, offset)
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, model.DocumentElementList{Elements: elements, Total: total})
}

func docListElements(ctx context.Context, db store.DB, c *catalog.Collection, d documentRow, limit, offset int) ([]model.DocumentElement, int, error) {
	var total int
	err := db.QueryRow(ctx, "SELECT count(*) FROM document_elements WHERE document_id = $1 AND collection_id = $2",
		d.ID, c.ID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}
	rows, err := db.Query(ctx, "SELECT "+docElementColumns+` FROM document_elements
WHERE document_id = $1 AND collection_id = $2 ORDER BY element_index LIMIT $3 OFFSET $4`, d.ID, c.ID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	elements, err := pgx.CollectRows(rows, docScanElement)
	if err != nil {
		return nil, 0, err
	}
	if elements == nil {
		elements = []model.DocumentElement{}
	}
	return elements, total, nil
}
