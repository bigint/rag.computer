package vectors

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/pgvector/pgvector-go"

	"github.com/bigint/rag.computer/server/catalog"
)

const chunkColumns = "id, document_id, chunk_index, text, metadata"

func documentText(id pgtype.UUID) *string {
	if !id.Valid {
		return nil
	}
	text := uuid.UUID(id.Bytes).String()
	return &text
}

func scanChunk(row pgx.CollectableRow) (Chunk, error) {
	var (
		chunk    Chunk
		document pgtype.UUID
	)
	if err := row.Scan(&chunk.ID, &document, &chunk.ChunkIndex, &chunk.Text, &chunk.Metadata); err != nil {
		return Chunk{}, err
	}
	chunk.DocumentID = documentText(document)
	if chunk.Metadata == nil {
		chunk.Metadata = map[string]any{}
	}
	return chunk, nil
}

func scanChunkWithEmbedding(row pgx.CollectableRow) (Chunk, error) {
	var (
		chunk     Chunk
		document  pgtype.UUID
		embedding pgvector.HalfVector
	)
	if err := row.Scan(&chunk.ID, &document, &chunk.ChunkIndex, &chunk.Text, &chunk.Metadata, &embedding); err != nil {
		return Chunk{}, err
	}
	chunk.DocumentID = documentText(document)
	chunk.Embedding = embedding.Slice()
	if chunk.Metadata == nil {
		chunk.Metadata = map[string]any{}
	}
	return chunk, nil
}

func (s *Store) Fetch(ctx context.Context, c *catalog.Collection, ids []string) ([]Chunk, error) {
	table, err := collectionTable(c)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return []Chunk{}, nil
	}
	rows, err := s.read().Query(ctx,
		"SELECT "+chunkColumns+", embedding FROM "+table+" WHERE id = ANY($1::text[]) ORDER BY document_id, chunk_index, id", ids)
	if err != nil {
		return nil, fmt.Errorf("fetch vectors: %w", err)
	}
	chunks, err := pgx.CollectRows(rows, scanChunkWithEmbedding)
	if err != nil {
		return nil, fmt.Errorf("fetch vectors: %w", err)
	}
	return chunks, nil
}

func (s *Store) Chunks(ctx context.Context, c *catalog.Collection, documentID string, limit, offset int) ([]Chunk, int64, error) {
	table, err := collectionTable(c)
	if err != nil {
		return nil, 0, err
	}
	id, err := uuid.Parse(documentID)
	if err != nil {
		return []Chunk{}, 0, nil
	}
	if limit <= 0 {
		limit = 10000
	}
	offset = max(offset, 0)
	var total int64
	if err := s.read().QueryRow(ctx, "SELECT count(*) FROM "+table+" WHERE document_id = $1", id).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count chunks: %w", err)
	}
	rows, err := s.read().Query(ctx,
		"SELECT "+chunkColumns+" FROM "+table+" WHERE document_id = $1 ORDER BY chunk_index, id LIMIT $2 OFFSET $3",
		id, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list chunks: %w", err)
	}
	chunks, err := pgx.CollectRows(rows, scanChunk)
	if err != nil {
		return nil, 0, fmt.Errorf("list chunks: %w", err)
	}
	return chunks, total, nil
}

func (s *Store) Stats(ctx context.Context, c *catalog.Collection) (Stats, error) {
	table, err := collectionTable(c)
	if err != nil {
		return Stats{}, err
	}
	stats := Stats{Index: IndexKind(c.Dimension)}
	err = s.read().QueryRow(ctx,
		"SELECT (SELECT count(*) FROM "+table+"), pg_total_relation_size($1::regclass)", c.VectorTable).
		Scan(&stats.Rows, &stats.TableBytes)
	if err != nil {
		return Stats{}, fmt.Errorf("measure vector table: %w", err)
	}
	return stats, nil
}

func (s *Store) TotalBytes(ctx context.Context) (int64, error) {
	var total int64
	err := s.read().QueryRow(ctx,
		`SELECT COALESCE(sum(pg_total_relation_size(format('%I', vector_table)::regclass)), 0)::bigint
FROM collections WHERE to_regclass(format('%I', vector_table)) IS NOT NULL`).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("measure vector tables: %w", err)
	}
	return total, nil
}
