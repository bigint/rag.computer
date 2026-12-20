package api

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/audit"
	"github.com/bigint/rag.computer/server/auth"
	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/hub"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/store"
)

const (
	usersPageSize    = 50
	usersPageMaximum = 200
)

var (
	usersErrEmailTaken       = httpapi.ErrMessage(http.StatusConflict, "That email is already registered.")
	usersErrLastAdminDemote  = httpapi.ErrMessage(http.StatusBadRequest, "You can't demote the last admin.")
	usersErrLastAdminDelete  = httpapi.ErrMessage(http.StatusBadRequest, "You can't delete the last admin.")
	usersErrDeleteOwnAccount = httpapi.ErrMessage(http.StatusBadRequest, "You can't delete your own account.")
)

func (s *AppState) usersRoutes() httpapi.Routes {
	return httpapi.Routes{
		{Pattern: "GET /v1/admin/users", Handler: s.handleListUsers},
		{Pattern: "POST /v1/admin/users", Handler: s.handleCreateUser},
		{Pattern: "PATCH /v1/admin/users/{id}", Handler: s.handleUpdateUser},
		{Pattern: "DELETE /v1/admin/users/{id}", Handler: s.handleDeleteUser},
	}
}

func usersCheckRole(invalid *form.FieldErrors, role model.Role) {
	if role != model.RoleAdmin && role != model.RoleMember {
		invalid.Add("role", "must be admin or member")
	}
}

func (s *AppState) handleListUsers(w http.ResponseWriter, r *http.Request) error {
	if _, err := admin(r); err != nil {
		return err
	}
	page, err := httpapi.ReadPage(r, usersPageSize, usersPageMaximum)
	if err != nil {
		return err
	}
	ctx := r.Context()
	db := s.Core.Store.Read()
	query := usersKeysetQuery{columns: auth.UserColumns, from: "users", ascending: true}
	sql, args := query.rows(page)
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return err
	}
	users, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.User, error) {
		return auth.ScanUser(row)
	})
	if err != nil {
		return err
	}
	users, next := usersTrimPage(users, page.Limit, func(u model.User) httpapi.Cursor {
		return httpapi.Cursor{CreatedAt: u.CreatedAt, ID: u.ID}
	})
	total, err := query.total(ctx, db, page)
	if err != nil {
		return err
	}
	if users == nil {
		users = []model.User{}
	}
	return httpapi.WriteJSON(w, http.StatusOK, model.UserList{Users: users, Total: total, NextCursor: next})
}

func (s *AppState) handleCreateUser(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if _, err := admin(r); err != nil {
		return err
	}
	input, err := httpapi.ReadJSON[model.CreateUserInput](r)
	if err != nil {
		return err
	}
	if input.Role == "" {
		input.Role = model.RoleAdmin
	}
	var invalid form.FieldErrors
	email, displayName := auth.CheckAccount(&invalid, input.Email, input.Password, input.DisplayName)
	usersCheckRole(&invalid, input.Role)
	if err := invalid.Err(); err != nil {
		return err
	}
	hash, err := auth.HashPassword(ctx, input.Password)
	if err != nil {
		return authFailure(err)
	}

	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	now := store.Now()
	user, err := auth.ScanUser(tx.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, display_name, role, created_at, updated_at)
         VALUES ($1, $2, $3, $4, $5, $5) RETURNING `+auth.UserColumns,
		email, hash, displayName, input.Role, now))
	if store.IsUnique(err) {
		return usersErrEmailTaken
	}
	if err != nil {
		return err
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "user.create", "user", user.ID.String(),
		map[string]any{"email": user.Email, "role": string(user.Role)})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.Core.Live.Changed(hub.TopicUsers)
	return httpapi.WriteJSON(w, http.StatusCreated, user)
}

func (s *AppState) handleUpdateUser(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if _, err := admin(r); err != nil {
		return err
	}
	id, err := usersPathID(r, "user")
	if err != nil {
		return err
	}
	input, err := httpapi.ReadJSON[model.UpdateUserInput](r)
	if err != nil {
		return err
	}
	var invalid form.FieldErrors
	var email, displayName string
	if input.Email != nil {
		email = auth.NormalizeEmail(*input.Email)
		if problem := auth.EmailProblem(email); problem != "" {
			invalid.Add("email", problem)
		}
	}
	if input.DisplayName != nil {
		displayName = strings.TrimSpace(*input.DisplayName)
		if problem := auth.DisplayNameProblem(displayName); problem != "" {
			invalid.Add("display_name", problem)
		}
	}
	if input.Role != nil {
		usersCheckRole(&invalid, *input.Role)
	}
	if input.Password != nil {
		if problem := auth.PasswordProblem(*input.Password); problem != "" {
			invalid.Add("password", problem)
		}
	}
	if err := invalid.Err(); err != nil {
		return err
	}
	var hash string
	if input.Password != nil {
		if hash, err = auth.HashPassword(ctx, *input.Password); err != nil {
			return authFailure(err)
		}
	}

	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	demoting := input.Role != nil && *input.Role != model.RoleAdmin
	admins := 0
	if demoting {
		if admins, err = usersLockAdmins(ctx, tx); err != nil {
			return err
		}
	}
	var currentRole model.Role
	err = tx.QueryRow(ctx, "SELECT role FROM users WHERE id = $1 FOR UPDATE", id).Scan(&currentRole)
	if errors.Is(err, pgx.ErrNoRows) {
		return errNoUser
	}
	if err != nil {
		return err
	}
	fields := []string{}
	if input.Email != nil {
		fields = append(fields, "email")
	}
	if input.DisplayName != nil {
		fields = append(fields, "display_name")
	}
	if input.Role != nil {
		if demoting && currentRole == model.RoleAdmin && admins <= 1 {
			return usersErrLastAdminDemote
		}
		fields = append(fields, "role")
	}
	if input.Password != nil {
		fields = append(fields, "password")
	}
	user, err := auth.ScanUser(tx.QueryRow(ctx,
		`UPDATE users SET
             email = CASE WHEN $2 THEN $3 ELSE email END,
             display_name = CASE WHEN $4 THEN $5 ELSE display_name END,
             role = COALESCE(NULLIF($6, ''), role),
             password_hash = COALESCE(NULLIF($7, ''), password_hash),
             updated_at = $8
         WHERE id = $1 RETURNING `+auth.UserColumns,
		id, input.Email != nil, email, input.DisplayName != nil, displayName,
		usersRoleText(input.Role), hash, store.Now()))
	if store.IsUnique(err) {
		return usersErrEmailTaken
	}
	if err != nil {
		return err
	}
	if input.Password != nil {
		if err := auth.EndUserSessions(ctx, tx, id); err != nil {
			return err
		}
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "user.update", "user", user.ID.String(),
		map[string]any{"email": user.Email, "fields": fields})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.Core.Live.Changed(hub.TopicUsers)
	return httpapi.WriteJSON(w, http.StatusOK, user)
}

func (s *AppState) handleDeleteUser(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, err := admin(r)
	if err != nil {
		return err
	}
	id, err := usersPathID(r, "user")
	if err != nil {
		return err
	}
	if p.UserID != nil && *p.UserID == id {
		return usersErrDeleteOwnAccount
	}

	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	admins, err := usersLockAdmins(ctx, tx)
	if err != nil {
		return err
	}
	var email string
	var role model.Role
	err = tx.QueryRow(ctx, "SELECT email, role FROM users WHERE id = $1 FOR UPDATE", id).Scan(&email, &role)
	if errors.Is(err, pgx.ErrNoRows) {
		return errNoUser
	}
	if err != nil {
		return err
	}
	if role == model.RoleAdmin && admins <= 1 {
		return usersErrLastAdminDelete
	}
	if _, err := tx.Exec(ctx, "DELETE FROM users WHERE id = $1", id); err != nil {
		return err
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "user.delete", "user", id.String(),
		map[string]any{"email": email, "role": string(role)})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.Core.Live.Changed(hub.TopicUsers, hub.TopicKeys)
	return httpapi.WriteJSON(w, http.StatusOK, model.Status{Status: "ok", Message: "User deleted."})
}

func usersLockAdmins(ctx context.Context, tx store.Tx) (int, error) {
	var count int
	err := tx.QueryRow(ctx,
		`SELECT count(*) FROM (SELECT id FROM users WHERE role = 'admin' ORDER BY id FOR UPDATE) AS admins`,
	).Scan(&count)
	return count, err
}

func usersRoleText(role *model.Role) string {
	if role == nil {
		return ""
	}
	return string(*role)
}
