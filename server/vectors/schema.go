package vectors

import (
	"context"
	"fmt"

	"github.com/bigint/rag.computer/server/store"
)

const MaxDimension = 16000

func (s *Store) Create(ctx context.Context, tx store.Tx, table string, dimension int) error {
	name, err := quoted(table)
	if err != nil {
		return err
	}
	if dimension < 1 || dimension > MaxDimension {
		return fmt.Errorf("a vector table needs between 1 and %d dimensions, not %d", MaxDimension, dimension)
	}
	statements := []string{
		fmt.Sprintf(`CREATE TABLE %s (
    id TEXT PRIMARY KEY,
    document_id UUID REFERENCES documents (id) ON DELETE CASCADE,
    chunk_index INTEGER NOT NULL DEFAULT 0,
    text TEXT NOT NULL DEFAULT '',
    metadata JSONB NOT NULL DEFAULT '{}',
    embedding halfvec(%d) NOT NULL,
    tsv tsvector GENERATED ALWAYS AS (to_tsvector('simple', text)) STORED
)`, name, dimension),
		fmt.Sprintf("CREATE INDEX ON %s USING gin (tsv)", name),
		fmt.Sprintf("CREATE INDEX ON %s (document_id, chunk_index)", name),
		fmt.Sprintf("CREATE INDEX ON %s USING gin (metadata jsonb_path_ops)", name),
	}
	if IndexKind(dimension) == "hnsw" {
		statements = append(statements, fmt.Sprintf("CREATE INDEX ON %s USING hnsw (embedding halfvec_cosine_ops)", name))
	}
	for _, statement := range statements {
		if _, err := tx.Exec(ctx, statement); err != nil {
			return fmt.Errorf("create vector table %s: %w", table, err)
		}
	}
	return nil
}

func (s *Store) Drop(ctx context.Context, tx store.Tx, table string) error {
	name, err := quoted(table)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "DROP TABLE IF EXISTS "+name); err != nil {
		return fmt.Errorf("drop vector table %s: %w", table, err)
	}
	return nil
}

func (s *Store) Truncate(ctx context.Context, tx store.Tx, table string) error {
	name, err := quoted(table)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "TRUNCATE "+name); err != nil {
		return fmt.Errorf("truncate vector table %s: %w", table, err)
	}
	return nil
}
