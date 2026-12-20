package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
)

const (
	auditDefaultLimit = 100
	auditMaxLimit     = 1000
)

var errBadActorID = httpapi.ErrMessage(http.StatusBadRequest, "That actor_id isn't a valid ID.")

func (s *AppState) auditRoutes() httpapi.Routes {
	return httpapi.Routes{
		{Pattern: "GET /v1/admin/audit", Handler: s.handleAuditLog},
	}
}

func queryActorID(r *http.Request) (*uuid.UUID, error) {
	raw := r.URL.Query().Get("actor_id")
	if raw == "" {
		return nil, nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, errBadActorID
	}
	return &id, nil
}

func (s *AppState) handleAuditLog(w http.ResponseWriter, r *http.Request) error {
	if _, err := admin(r); err != nil {
		return err
	}
	page, err := httpapi.ReadPage(r, auditDefaultLimit, auditMaxLimit)
	if err != nil {
		return err
	}
	query := r.URL.Query()
	action, resourceType := query.Get("action"), query.Get("resource_type")
	var invalid form.FieldErrors
	limitLength(&invalid, "action", action, 100)
	limitLength(&invalid, "resource_type", resourceType, 50)
	if err := invalid.Err(); err != nil {
		return err
	}
	actorID, err := queryActorID(r)
	if err != nil {
		return err
	}

	var clauses []string
	var args []any
	add := func(clause string, arg any) {
		args = append(args, arg)
		clauses = append(clauses, fmt.Sprintf(clause, len(args)))
	}
	if action != "" {
		add("action = $%d", action)
	}
	if actorID != nil {
		add("actor_id = $%d", *actorID)
	}
	if resourceType != "" {
		add("resource_type = $%d", resourceType)
	}
	filter := "TRUE"
	if len(clauses) > 0 {
		filter = strings.Join(clauses, " AND ")
	}

	ctx := r.Context()
	db := s.Core.Store.Read()
	out := model.AuditLogList{Entries: []model.AuditLogEntry{}}
	if page.IncludeTotal {
		var total int
		if err := db.QueryRow(ctx, "SELECT count(*) FROM audit_log WHERE "+filter, args...).Scan(&total); err != nil {
			return err
		}
		out.Total = &total
	}
	offset := page.Offset
	if page.Cursor != nil {
		args = append(args, page.Cursor.CreatedAt, page.Cursor.ID)
		filter += fmt.Sprintf(" AND (created_at, id) < ($%d, $%d)", len(args)-1, len(args))
		offset = 0
	}
	rows, err := db.Query(ctx, fmt.Sprintf(`SELECT id, actor_id, actor_email, api_key_id, action, resource_type,
    resource_id, metadata, ip, user_agent, created_at
FROM audit_log WHERE %s ORDER BY created_at DESC, id DESC LIMIT %d OFFSET %d`, filter, page.Limit+1, offset), args...)
	if err != nil {
		return err
	}
	entries, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.AuditLogEntry, error) {
		var e model.AuditLogEntry
		err := row.Scan(&e.ID, &e.ActorID, &e.ActorEmail, &e.APIKeyID, &e.Action, &e.ResourceType, &e.ResourceID,
			&e.Metadata, &e.IP, &e.UserAgent, &e.CreatedAt)
		if e.Metadata == nil {
			e.Metadata = map[string]any{}
		}
		return e, err
	})
	if err != nil {
		return err
	}
	if len(entries) > page.Limit {
		entries = entries[:page.Limit]
		last := entries[len(entries)-1]
		next := httpapi.EncodeCursor(httpapi.Cursor{CreatedAt: last.CreatedAt, ID: last.ID})
		out.NextCursor = &next
	}
	out.Entries = entries
	return httpapi.WriteJSON(w, http.StatusOK, out)
}
