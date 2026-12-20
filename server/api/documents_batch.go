package api

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"

	"github.com/bigint/rag.computer/server/auth"
	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
)

func (s *AppState) docReadBatch(r *http.Request, scope, verb string) (*auth.Principal, *catalog.Collection, []uuid.UUID, error) {
	p, c, err := s.docScope(r, scope)
	if err != nil {
		return nil, nil, nil, err
	}
	input, err := httpapi.ReadJSON[model.DocumentIDs](r)
	if err != nil {
		return nil, nil, nil, err
	}
	if len(input.DocumentIDs) > docBatchLimit {
		return nil, nil, nil, httpapi.ErrMessage(http.StatusBadRequest,
			fmt.Sprintf("Maximum %d documents per batch %s.", docBatchLimit, verb))
	}
	ids, err := docBatchIDs(input)
	if err != nil {
		return nil, nil, nil, err
	}
	return p, c, ids, nil
}

func (s *AppState) handleBatchDocumentStatus(w http.ResponseWriter, r *http.Request) error {
	p, c, ids, err := s.docReadBatch(r, docScopeRead, "status")
	if err != nil {
		return err
	}
	found, err := s.docBatchFind(r.Context(), p, c, ids)
	if err != nil {
		return err
	}
	items := []model.DocumentStatusItem{}
	for _, id := range ids {
		if d, ok := found[id]; ok {
			items = append(items, d.statusItem(c.Name))
		}
	}
	return httpapi.WriteJSON(w, http.StatusOK, model.DocumentStatusList{Documents: items, Total: len(items)})
}

func (s *AppState) handleBatchGetDocuments(w http.ResponseWriter, r *http.Request) error {
	p, c, ids, err := s.docReadBatch(r, docScopeRead, "get")
	if err != nil {
		return err
	}
	found, err := s.docBatchFind(r.Context(), p, c, ids)
	if err != nil {
		return err
	}
	docs := []model.Document{}
	for _, id := range ids {
		if d, ok := found[id]; ok {
			docs = append(docs, d.response(c.Name))
		}
	}
	return httpapi.WriteJSON(w, http.StatusOK, model.DocumentBatch{Documents: docs, Total: len(docs)})
}
