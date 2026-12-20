package api

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/vectors"
)

type statsDocumentFootprint struct {
	documents int64
	chunks    int64
	bytes     int64
}

func (s *AppState) handleVectorStorageOverview(w http.ResponseWriter, r *http.Request) error {
	if _, err := admin(r); err != nil {
		return err
	}
	ctx := r.Context()
	db := s.Core.Store.Read()
	out := model.VectorStorageOverview{
		Provider:    "postgres",
		Health:      model.VectorStorageHealth{Status: "ok"},
		Collections: []model.VectorStorageCollection{},
	}
	version, err := s.Vectors.Version(ctx)
	if err != nil {
		category := errorCategory(err)
		out.Health = model.VectorStorageHealth{Status: "error", Error: &category}
	} else {
		out.Health.Version = &version
	}
	rows, err := db.Query(ctx,
		`SELECT collection_id, count(*), COALESCE(sum(chunk_count), 0)::bigint, COALESCE(sum(file_size), 0)::bigint
         FROM documents GROUP BY collection_id`)
	if err != nil {
		return err
	}
	footprints := map[uuid.UUID]statsDocumentFootprint{}
	var id uuid.UUID
	var f statsDocumentFootprint
	_, err = pgx.ForEachRow(rows, []any{&id, &f.documents, &f.chunks, &f.bytes}, func() error {
		footprints[id] = f
		return nil
	})
	if err != nil {
		return err
	}
	rows, err = db.Query(ctx, "SELECT "+catalog.Columns+" FROM collections ORDER BY name")
	if err != nil {
		return err
	}
	collections, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*catalog.Collection, error) {
		return catalog.Scan(row)
	})
	if err != nil {
		return err
	}
	totals := &out.Totals
	for _, c := range collections {
		docs := footprints[c.ID]
		item := model.VectorStorageCollection{
			Name:        c.Name,
			Documents:   docs.documents,
			Chunks:      docs.chunks,
			Bytes:       docs.bytes,
			VectorIndex: model.VectorIndex(vectors.IndexKind(c.Dimension)),
		}
		if stats, err := s.Vectors.Stats(ctx, c); err == nil {
			item.VectorRows, item.VectorBytes = stats.Rows, stats.TableBytes
		}
		out.Collections = append(out.Collections, item)
		totals.Collections++
		totals.Documents += item.Documents
		totals.Chunks += item.Chunks
		totals.Bytes += item.Bytes
		totals.VectorRows += item.VectorRows
		totals.VectorBytes += item.VectorBytes
	}
	return httpapi.WriteJSON(w, http.StatusOK, out)
}
