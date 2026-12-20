package api

import (
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
)

const (
	docPageSize    = 100
	docPageMaximum = 1000
	docSearchLimit = 200
)

var docSortColumns = map[string]string{
	"created_at":  "created_at",
	"updated_at":  "updated_at",
	"filename":    "filename",
	"file_size":   "file_size",
	"chunk_count": "chunk_count",
	"status":      "status",
}

type docListQuery struct {
	where  []string
	args   []any
	sort   string
	order  string
	page   httpapi.Page
	prefix string
}

func (q *docListQuery) add(clause string, values ...any) {
	for _, value := range values {
		q.args = append(q.args, value)
		clause = strings.Replace(clause, "?", fmt.Sprintf("$%d", len(q.args)), 1)
	}
	q.where = append(q.where, clause)
}

func (q *docListQuery) filter() string {
	if len(q.where) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(q.where, " AND ")
}

func (q *docListQuery) rows(columns, from string) (string, []any) {
	where := append([]string(nil), q.where...)
	args := append([]any(nil), q.args...)
	direction, compare := "DESC", "<"
	if q.order == "asc" {
		direction, compare = "ASC", ">"
	}
	if q.page.Cursor != nil {
		args = append(args, q.page.Cursor.CreatedAt, q.page.Cursor.ID)
		where = append(where, fmt.Sprintf("(%screated_at, %sid) %s ($%d, $%d)",
			q.prefix, q.prefix, compare, len(args)-1, len(args)))
	}
	sql := "SELECT " + columns + " FROM " + from
	if len(where) > 0 {
		sql += " WHERE " + strings.Join(where, " AND ")
	}
	args = append(args, q.page.Limit+1)
	sql += fmt.Sprintf(" ORDER BY %s%s %s, %sid %s LIMIT $%d", q.prefix, q.sort, direction, q.prefix, direction, len(args))
	if q.page.Cursor == nil && q.page.Offset > 0 {
		args = append(args, q.page.Offset)
		sql += fmt.Sprintf(" OFFSET $%d", len(args))
	}
	return sql, args
}

func docReadListQuery(r *http.Request, prefix string) (*docListQuery, error) {
	query := r.URL.Query()
	page, err := httpapi.ReadPage(r, docPageSize, docPageMaximum)
	if err != nil {
		return nil, err
	}
	q := &docListQuery{page: page, prefix: prefix, sort: "created_at", order: "desc"}
	if sort := query.Get("sort"); sort != "" {
		column, ok := docSortColumns[sort]
		if !ok {
			return nil, httpapi.ErrMessage(http.StatusBadRequest, "That document sort isn't supported.")
		}
		q.sort = column
	}
	if order := query.Get("order"); order != "" {
		if order != "asc" && order != "desc" {
			return nil, httpapi.ErrMessage(http.StatusBadRequest, "The document order must be asc or desc.")
		}
		q.order = order
	}
	if page.Cursor != nil && q.sort != "created_at" {
		return nil, httpapi.ErrMessage(http.StatusBadRequest, "Cursor pagination needs sort=created_at.")
	}
	search := strings.TrimSpace(query.Get("q"))
	if utf8.RuneCountInString(query.Get("q")) > docSearchLimit {
		return nil, form.Invalid("q", fmt.Sprintf("must be at most %d characters", docSearchLimit))
	}
	if search != "" {
		pattern := "%" + docEscapeLike(search) + "%"
		q.add(fmt.Sprintf("(%[1]sfilename ILIKE ? OR %[1]sfile_type ILIKE ? OR %[1]serror_message ILIKE ? OR %[1]sid::text ILIKE ?)",
			prefix), pattern, pattern, pattern, pattern)
	}
	if status := query.Get("status"); status != "" {
		q.add(prefix+"status = ?", status)
	}
	return q, nil
}

func docEscapeLike(text string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(text)
}

func (s *AppState) handleListDocuments(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, c, err := s.docScope(r, docScopeRead)
	if err != nil {
		return err
	}
	q, err := docReadListQuery(r, "")
	if err != nil {
		return err
	}
	q.add("collection_id = ?", c.ID)
	forced, err := tenantFilter(p, docTenantField(c))
	if err != nil {
		return err
	}
	if forced != nil {
		q.add("metadata @> ?", map[string]any{docTenantField(c): p.Tenant})
	}
	db := s.Core.Store.Read()
	sql, args := q.rows(docColumns, "documents")
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return err
	}
	docs, err := docCollect(rows)
	if err != nil {
		return err
	}
	docs, next := docTrimPage(docs, q.page.Limit, func(d documentRow) httpapi.Cursor {
		return httpapi.Cursor{CreatedAt: d.CreatedAt, ID: d.ID}
	})
	if q.sort != "created_at" {
		next = nil
	}
	var total *int
	if q.page.IncludeTotal {
		var count int
		if err := db.QueryRow(ctx, "SELECT count(*) FROM documents"+q.filter(), q.args...).Scan(&count); err != nil {
			return err
		}
		total = &count
	}
	return httpapi.WriteJSON(w, http.StatusOK, model.DocumentList{
		Documents: docResponses(docs, c.Name), Total: total, NextCursor: next,
	})
}

func (s *AppState) handleListAllDocuments(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, err := requireScope(r, docScopeRead)
	if err != nil {
		return err
	}
	q, err := docReadListQuery(r, "d.")
	if err != nil {
		return err
	}
	if name := r.URL.Query().Get("collection"); name != "" {
		q.add("c.name = ?", name)
	}
	if p.Pinned() {
		q.add("c.name = ?", p.Collection)
	}
	switch {
	case p.Tenant != "":
		q.add("(c.tenant_field IS NULL OR d.metadata ->> c.tenant_field = ?)", p.Tenant)
	case !p.Admin():
		q.add("c.tenant_field IS NULL")
	}
	from := "documents d JOIN collections c ON c.id = d.collection_id"
	columns := "c.name, " + docPrefixedColumns("d.")
	db := s.Core.Store.Read()
	sql, args := q.rows(columns, from)
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return err
	}
	type named struct {
		row  documentRow
		name string
	}
	found, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (named, error) {
		var name string
		d, err := docScan(docPrefixScanner{row: row, first: &name})
		return named{row: d, name: name}, err
	})
	if err != nil {
		return err
	}
	found, next := docTrimPage(found, q.page.Limit, func(n named) httpapi.Cursor {
		return httpapi.Cursor{CreatedAt: n.row.CreatedAt, ID: n.row.ID}
	})
	if q.sort != "created_at" {
		next = nil
	}
	var total *int
	if q.page.IncludeTotal {
		var count int
		if err := db.QueryRow(ctx, "SELECT count(*) FROM "+from+q.filter(), q.args...).Scan(&count); err != nil {
			return err
		}
		total = &count
	}
	docs := make([]model.GlobalDocument, 0, len(found))
	for _, n := range found {
		docs = append(docs, model.GlobalDocument{Document: n.row.response(n.name), CollectionName: n.name})
	}
	return httpapi.WriteJSON(w, http.StatusOK, model.GlobalDocumentList{Documents: docs, Total: total, NextCursor: next})
}

func docPrefixedColumns(prefix string) string {
	fields := strings.Split(docColumns, ",")
	for i, field := range fields {
		fields[i] = prefix + strings.TrimSpace(field)
	}
	return strings.Join(fields, ", ")
}

type docPrefixScanner struct {
	row   pgx.Row
	first any
}

func (p docPrefixScanner) Scan(dest ...any) error {
	return p.row.Scan(append([]any{p.first}, dest...)...)
}

func docTrimPage[T any](rows []T, limit int, cursorOf func(T) httpapi.Cursor) ([]T, *string) {
	if len(rows) <= limit {
		return rows, nil
	}
	rows = rows[:limit]
	next := httpapi.EncodeCursor(cursorOf(rows[limit-1]))
	return rows, &next
}
