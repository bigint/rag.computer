package api

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/store"
)

type usersKeysetQuery struct {
	columns   string
	from      string
	where     []string
	args      []any
	ascending bool
}

func (q usersKeysetQuery) filter() string {
	if len(q.where) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(q.where, " AND ")
}

func (q usersKeysetQuery) rows(page httpapi.Page) (string, []any) {
	where := append([]string(nil), q.where...)
	args := append([]any(nil), q.args...)
	order, compare := "DESC", "<"
	if q.ascending {
		order, compare = "ASC", ">"
	}
	if page.Cursor != nil {
		args = append(args, page.Cursor.CreatedAt, page.Cursor.ID)
		where = append(where, fmt.Sprintf("(created_at, id) %s ($%d, $%d)", compare, len(args)-1, len(args)))
	}
	sql := "SELECT " + q.columns + " FROM " + q.from
	if len(where) > 0 {
		sql += " WHERE " + strings.Join(where, " AND ")
	}
	args = append(args, page.Limit+1)
	sql += fmt.Sprintf(" ORDER BY created_at %s, id %s LIMIT $%d", order, order, len(args))
	if page.Cursor == nil && page.Offset > 0 {
		args = append(args, page.Offset)
		sql += fmt.Sprintf(" OFFSET $%d", len(args))
	}
	return sql, args
}

func (q usersKeysetQuery) total(ctx context.Context, db store.DB, page httpapi.Page) (*int, error) {
	if !page.IncludeTotal {
		return nil, nil
	}
	var count int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM "+q.from+q.filter(), q.args...).Scan(&count); err != nil {
		return nil, err
	}
	return &count, nil
}

func usersTrimPage[T any](rows []T, limit int, cursorOf func(T) httpapi.Cursor) ([]T, *string) {
	if len(rows) <= limit {
		return rows, nil
	}
	rows = rows[:limit]
	next := httpapi.EncodeCursor(cursorOf(rows[limit-1]))
	return rows, &next
}

func usersPathID(r *http.Request, kind string) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return uuid.UUID{}, httpapi.ErrNotFound(kind)
	}
	return id, nil
}

func usersCollectionExists(ctx context.Context, db store.DB, name string) (bool, error) {
	var exists bool
	err := db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM collections WHERE name = $1)", name).Scan(&exists)
	return exists, err
}
