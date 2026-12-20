package vectors

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"

	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/core"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/store"
)

var ErrNoExtension = errors.New("pgvector isn't installed in this database.")

var ErrTableName = errors.New("That vector table name isn't one bigRAG made.")

const MaxIndexedDimension = 4000

var tablePattern = regexp.MustCompile(`^chunks_[0-9a-f]{32}$`)

type Store struct {
	core *core.Core
}

func New(c *core.Core) *Store {
	return &Store{core: c}
}

type Chunk struct {
	ID         string         `json:"id"`
	DocumentID *string        `json:"document_id"`
	ChunkIndex int            `json:"chunk_index"`
	Text       string         `json:"text"`
	Metadata   map[string]any `json:"metadata"`
	Embedding  []float32      `json:"-"`
}

type Hit struct {
	Chunk
	Score float64 `json:"score"`
}

type SearchOptions struct {
	TopK     int
	MinScore *float64
	Filter   *Filter
	Pool     int
}

type Stats struct {
	Rows       int64  `json:"rows"`
	TableBytes int64  `json:"table_bytes"`
	Index      string `json:"index"`
}

func IndexKind(dimension int) string {
	if dimension <= MaxIndexedDimension {
		return "hnsw"
	}
	return "exact"
}

func ValidTable(table string) bool {
	return tablePattern.MatchString(table)
}

func quoted(table string) (string, error) {
	if !ValidTable(table) {
		return "", ErrTableName
	}
	return pgx.Identifier{table}.Sanitize(), nil
}

func collectionTable(c *catalog.Collection) (string, error) {
	return quoted(c.VectorTable)
}

func dimensionMismatch(got, want int) error {
	return httpapi.ErrMessage(http.StatusConflict,
		fmt.Sprintf("That vector has %d dimensions; this collection expects %d.", got, want))
}

func (s *Store) read() store.DB {
	return s.core.Store.Read()
}

func (s *Store) Version(ctx context.Context) (string, error) {
	var version *string
	err := s.read().QueryRow(ctx,
		"SELECT (SELECT extversion FROM pg_extension WHERE extname = 'vector')").Scan(&version)
	if err != nil {
		return "", err
	}
	if version == nil {
		return "", ErrNoExtension
	}
	return *version, nil
}
