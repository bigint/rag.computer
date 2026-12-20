package api

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"github.com/google/uuid"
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
	apiKeysPageSize    = 50
	apiKeysPageMaximum = 200
	keysMaxName        = 80
	keysMaxPinnedName  = 80
	keysMaxTenant      = 200
)

const keysColumns = "id, name, prefix, active, permissions, last_used_at, expires_at, created_at, updated_at"

const keysNotMCP = "NOT (permissions ? 'mcp')"

var keysErrNoAPIKey = httpapi.ErrNotFound("API key")

func (s *AppState) apikeysRoutes() httpapi.Routes {
	return httpapi.Routes{
		{Pattern: "GET /v1/admin/api-keys", Handler: s.handleListAPIKeys},
		{Pattern: "POST /v1/admin/api-keys", Handler: s.handleCreateAPIKey},
		{Pattern: "PATCH /v1/admin/api-keys/{id}", Handler: s.handleUpdateAPIKey},
		{Pattern: "POST /v1/admin/api-keys/{id}/rotate", Handler: s.handleRotateAPIKey},
		{Pattern: "DELETE /v1/admin/api-keys/{id}", Handler: s.handleDeleteAPIKey},
	}
}

func (s *AppState) handleListAPIKeys(w http.ResponseWriter, r *http.Request) error {
	if _, err := admin(r); err != nil {
		return err
	}
	page, err := httpapi.ReadPage(r, apiKeysPageSize, apiKeysPageMaximum)
	if err != nil {
		return err
	}
	ctx := r.Context()
	db := s.Core.Store.Read()
	query := usersKeysetQuery{columns: keysColumns, from: "api_keys", where: []string{keysNotMCP}}
	sql, args := query.rows(page)
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return err
	}
	found, err := keysCollect(rows)
	if err != nil {
		return err
	}
	found, next := usersTrimPage(found, page.Limit, func(k keysRow) httpapi.Cursor {
		return httpapi.Cursor{CreatedAt: k.CreatedAt, ID: k.ID}
	})
	total, err := query.total(ctx, db, page)
	if err != nil {
		return err
	}
	keys := make([]model.APIKey, 0, len(found))
	for _, k := range found {
		keys = append(keys, k.apiKey())
	}
	return httpapi.WriteJSON(w, http.StatusOK, model.APIKeyList{Keys: keys, Total: total, NextCursor: next})
}

func (s *AppState) handleCreateAPIKey(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, err := admin(r)
	if err != nil {
		return err
	}
	input, err := httpapi.ReadJSON[model.CreateAPIKeyInput](r)
	if err != nil {
		return err
	}
	var invalid form.FieldErrors
	name := keysCheckName(&invalid, input.Name)
	permissions := auth.Permissions{
		Scopes:     keysCheckScopes(&invalid, input.Scopes),
		Collection: keysCheckPinText(&invalid, "collection", input.Collection, keysMaxPinnedName),
		Tenant:     keysCheckPinText(&invalid, "tenant", input.Tenant, keysMaxTenant),
	}
	if err := keysCheckPinnedCollection(ctx, s.Core.Store.Read(), &invalid, permissions.Collection); err != nil {
		return err
	}
	if err := invalid.Err(); err != nil {
		return err
	}
	secret := auth.NewAPIKey()

	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	now := store.Now()
	key, err := keysScan(tx.QueryRow(ctx,
		`INSERT INTO api_keys (user_id, name, key_digest, prefix, permissions, expires_at, created_at, updated_at)
         VALUES ($1, $2, $3, $4, $5, $6, $7, $7) RETURNING `+keysColumns,
		p.UserID, name, secret.Digest, secret.Prefix, permissions.Map(), input.ExpiresAt, now))
	if err != nil {
		return err
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "api_key.create", "api_key", key.ID.String(),
		map[string]any{
			"name":       name,
			"scopes":     permissions.Scopes,
			"collection": keysOptionalText(permissions.Collection),
			"tenant":     keysOptionalText(permissions.Tenant),
		})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.Core.Live.Changed(hub.TopicKeys)
	return keysSecretResponse(w, http.StatusCreated, model.CreatedAPIKey{APIKey: key.apiKey(), Key: secret.Secret})
}

func keysLock(ctx context.Context, tx store.Tx, id uuid.UUID) (keysRow, error) {
	key, err := keysScan(tx.QueryRow(ctx,
		"SELECT "+keysColumns+" FROM api_keys WHERE id = $1 AND "+keysNotMCP+" FOR UPDATE", id))
	if errors.Is(err, pgx.ErrNoRows) {
		return keysRow{}, keysErrNoAPIKey
	}
	return key, err
}

func (s *AppState) handleUpdateAPIKey(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if _, err := admin(r); err != nil {
		return err
	}
	id, err := usersPathID(r, "API key")
	if err != nil {
		return err
	}
	input, err := httpapi.ReadJSON[model.UpdateAPIKeyInput](r)
	if err != nil {
		return err
	}
	var invalid form.FieldErrors
	var name string
	if input.Name != nil {
		name = keysCheckName(&invalid, *input.Name)
	}
	var scopes []string
	if input.Scopes != nil {
		scopes = keysCheckScopes(&invalid, *input.Scopes)
	}
	collection := keysCheckPinText(&invalid, "collection", input.Collection, keysMaxPinnedName)
	tenant := keysCheckPinText(&invalid, "tenant", input.Tenant, keysMaxTenant)
	if err := keysCheckPinnedCollection(ctx, s.Core.Store.Read(), &invalid, collection); err != nil {
		return err
	}
	if err := invalid.Err(); err != nil {
		return err
	}

	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	key, err := keysLock(ctx, tx, id)
	if err != nil {
		return err
	}
	fields := []string{}
	if input.Name != nil {
		key.Name = name
		fields = append(fields, "name")
	}
	if input.Active != nil {
		key.Active = *input.Active
		fields = append(fields, "active")
	}
	if input.ExpiresAt != nil {
		key.ExpiresAt = input.ExpiresAt
		fields = append(fields, "expires_at")
	}
	if input.Scopes != nil {
		key.Permissions.Scopes = scopes
		fields = append(fields, "scopes")
	}
	if input.Collection != nil {
		key.Permissions.Collection = collection
		fields = append(fields, "collection")
	}
	if input.Tenant != nil {
		key.Permissions.Tenant = tenant
		fields = append(fields, "tenant")
	}
	if key.Permissions.Scopes == nil {
		key.Permissions.Scopes = slices.Clone(auth.DefaultScopes)
	}
	key, err = keysScan(tx.QueryRow(ctx,
		`UPDATE api_keys SET name = $2, active = $3, expires_at = $4, permissions = $5, updated_at = $6
         WHERE id = $1 RETURNING `+keysColumns,
		id, key.Name, key.Active, key.ExpiresAt, key.Permissions.Map(), store.Now()))
	if err != nil {
		return err
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "api_key.update", "api_key", id.String(),
		map[string]any{"name": key.Name, "fields": fields})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.Core.Live.Changed(hub.TopicKeys)
	return httpapi.WriteJSON(w, http.StatusOK, key.apiKey())
}

func (s *AppState) handleRotateAPIKey(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if _, err := admin(r); err != nil {
		return err
	}
	id, err := usersPathID(r, "API key")
	if err != nil {
		return err
	}
	secret := auth.NewAPIKey()

	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	key, err := keysScan(tx.QueryRow(ctx,
		`UPDATE api_keys SET key_digest = $2, prefix = $3, last_used_at = NULL, active = true, updated_at = $4
         WHERE id = $1 AND `+keysNotMCP+` RETURNING `+keysColumns,
		id, secret.Digest, secret.Prefix, store.Now()))
	if errors.Is(err, pgx.ErrNoRows) {
		return keysErrNoAPIKey
	}
	if err != nil {
		return err
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "api_key.rotate", "api_key", id.String(),
		map[string]any{"name": key.Name})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.Core.Live.Changed(hub.TopicKeys)
	return keysSecretResponse(w, http.StatusOK, model.CreatedAPIKey{APIKey: key.apiKey(), Key: secret.Secret})
}

func (s *AppState) handleDeleteAPIKey(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	if _, err := admin(r); err != nil {
		return err
	}
	id, err := usersPathID(r, "API key")
	if err != nil {
		return err
	}

	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	var name string
	err = tx.QueryRow(ctx, "DELETE FROM api_keys WHERE id = $1 AND "+keysNotMCP+" RETURNING name", id).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) {
		return keysErrNoAPIKey
	}
	if err != nil {
		return err
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "api_key.delete", "api_key", id.String(),
		map[string]any{"name": name})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.Core.Live.Changed(hub.TopicKeys)
	return httpapi.WriteJSON(w, http.StatusOK, model.Status{Status: "ok", Message: "API key deleted."})
}
