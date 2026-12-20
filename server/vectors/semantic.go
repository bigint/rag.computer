package vectors

import (
	"context"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/pgvector/pgvector-go"

	"github.com/bigint/rag.computer/server/catalog"
)

const defaultTopK = 10

const maxEfSearch = 1000

func efSearch(k int) int {
	return min(max(40, k*2), maxEfSearch)
}

func (s *Store) Semantic(ctx context.Context, c *catalog.Collection, vector []float32, o SearchOptions) ([]Hit, error) {
	table, err := collectionTable(c)
	if err != nil {
		return nil, err
	}
	if len(vector) != c.Dimension {
		return nil, dimensionMismatch(len(vector), c.Dimension)
	}
	k := o.TopK
	if k <= 0 {
		k = defaultTopK
	}
	tx, err := s.core.Store.Read().BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, fmt.Errorf("search vectors: %w", err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if _, err := tx.Exec(ctx, "SELECT set_config('hnsw.ef_search', $1, true)", strconv.Itoa(efSearch(k))); err != nil {
		return nil, fmt.Errorf("search vectors: %w", err)
	}
	if o.Filter != nil {
		if _, err := tx.Exec(ctx, "SELECT set_config('hnsw.iterative_scan', 'relaxed_order', true)"); err != nil {
			return nil, fmt.Errorf("search vectors: %w", err)
		}
	}
	where, filterArgs := o.Filter.clause(3)
	query := `WITH nearest AS MATERIALIZED (
    SELECT id, document_id, chunk_index, text, metadata, embedding <=> $1::halfvec AS distance
    FROM ` + table + `
    WHERE ` + where + `
    ORDER BY embedding <=> $1::halfvec
    LIMIT $2
)
SELECT id, document_id, chunk_index, text, metadata, GREATEST(0, 1 - distance)::float8 AS score
FROM nearest
WHERE $3::float8 IS NULL OR 1 - distance >= $3::float8
ORDER BY distance, id`
	args := append([]any{pgvector.NewHalfVector(vector), k, o.MinScore}, filterArgs...)
	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("search vectors: %w", err)
	}
	hits, err := pgx.CollectRows(rows, scanHit)
	if err != nil {
		return nil, fmt.Errorf("search vectors: %w", err)
	}
	return hits, nil
}

func scanHit(row pgx.CollectableRow) (Hit, error) {
	var (
		hit      Hit
		document pgtype.UUID
	)
	if err := row.Scan(&hit.ID, &document, &hit.ChunkIndex, &hit.Text, &hit.Metadata, &hit.Score); err != nil {
		return Hit{}, err
	}
	hit.DocumentID = documentText(document)
	if hit.Metadata == nil {
		hit.Metadata = map[string]any{}
	}
	return hit, nil
}
