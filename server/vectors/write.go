package vectors

import (
	"context"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/pgvector/pgvector-go"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/store"
)

const insertBatch = 500

func (s *Store) Insert(ctx context.Context, db store.DB, c *catalog.Collection, chunks []Chunk) error {
	table, err := collectionTable(c)
	if err != nil {
		return err
	}
	unique := lastByID(chunks)
	for start := 0; start < len(unique); start += insertBatch {
		end := min(start+insertBatch, len(unique))
		if err := insertRows(ctx, db, table, c.Dimension, unique[start:end]); err != nil {
			return err
		}
	}
	return nil
}

func lastByID(chunks []Chunk) []Chunk {
	position := make(map[string]int, len(chunks))
	unique := make([]Chunk, 0, len(chunks))
	for _, chunk := range chunks {
		if i, seen := position[chunk.ID]; seen {
			unique[i] = chunk
			continue
		}
		position[chunk.ID] = len(unique)
		unique = append(unique, chunk)
	}
	return unique
}

func insertRows(ctx context.Context, db store.DB, table string, dimension int, chunks []Chunk) error {
	var (
		ids        = make([]string, len(chunks))
		documents  = make([]pgtype.UUID, len(chunks))
		indexes    = make([]int32, len(chunks))
		texts      = make([]string, len(chunks))
		metadata   = make([]map[string]any, len(chunks))
		embeddings = make([]pgvector.HalfVector, len(chunks))
	)
	for i, chunk := range chunks {
		if chunk.ID == "" {
			return httpapi.ErrMessage(http.StatusBadRequest, "Every vector needs an id.")
		}
		if len(chunk.Embedding) != dimension {
			return dimensionMismatch(len(chunk.Embedding), dimension)
		}
		if chunk.DocumentID != nil && *chunk.DocumentID != "" {
			id, err := uuid.Parse(*chunk.DocumentID)
			if err != nil {
				return fmt.Errorf("chunk %s has a document id that isn't a UUID: %w", chunk.ID, err)
			}
			documents[i] = pgtype.UUID{Bytes: id, Valid: true}
		}
		ids[i] = chunk.ID
		indexes[i] = int32(chunk.ChunkIndex)
		texts[i] = chunk.Text
		metadata[i] = chunk.Metadata
		if metadata[i] == nil {
			metadata[i] = map[string]any{}
		}
		embeddings[i] = pgvector.NewHalfVector(chunk.Embedding)
	}
	_, err := db.Exec(ctx, `INSERT INTO `+table+` (id, document_id, chunk_index, text, metadata, embedding)
SELECT * FROM unnest($1::text[], $2::uuid[], $3::int4[], $4::text[], $5::jsonb[], $6::halfvec[])
ON CONFLICT (id) DO UPDATE SET document_id = EXCLUDED.document_id, chunk_index = EXCLUDED.chunk_index,
    text = EXCLUDED.text, metadata = EXCLUDED.metadata, embedding = EXCLUDED.embedding`,
		ids, documents, indexes, texts, metadata, embeddings)
	if err != nil {
		return fmt.Errorf("insert vectors: %w", err)
	}
	return nil
}

func (s *Store) DeleteIDs(ctx context.Context, db store.DB, c *catalog.Collection, ids []string) (int64, error) {
	table, err := collectionTable(c)
	if err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, nil
	}
	tag, err := db.Exec(ctx, "DELETE FROM "+table+" WHERE id = ANY($1::text[])", ids)
	if err != nil {
		return 0, fmt.Errorf("delete vectors: %w", err)
	}
	return tag.RowsAffected(), nil
}

func (s *Store) DeleteFilter(ctx context.Context, db store.DB, c *catalog.Collection, f *Filter) (int64, error) {
	table, err := collectionTable(c)
	if err != nil {
		return 0, err
	}
	if f == nil || f.SQL == "" {
		return 0, httpapi.ErrMessage(http.StatusBadRequest, "Deleting by filter needs a filter.")
	}
	where, args := f.clause(0)
	tag, err := db.Exec(ctx, "DELETE FROM "+table+" WHERE "+where, args...)
	if err != nil {
		return 0, fmt.Errorf("delete vectors: %w", err)
	}
	return tag.RowsAffected(), nil
}

func (s *Store) DeleteDocument(ctx context.Context, db store.DB, c *catalog.Collection, documentID string) error {
	table, err := collectionTable(c)
	if err != nil {
		return err
	}
	id, err := uuid.Parse(documentID)
	if err != nil {
		return fmt.Errorf("delete document vectors: %w", err)
	}
	if _, err := db.Exec(ctx, "DELETE FROM "+table+" WHERE document_id = $1", id); err != nil {
		return fmt.Errorf("delete document vectors: %w", err)
	}
	return nil
}
