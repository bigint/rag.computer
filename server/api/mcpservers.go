package api

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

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
	mcpMaxTitle      = 80
	mcpMaxServerName = 60
	mcpKeyNamePrefix = "mcp:"
	mcpDefaultName   = "bigrag"
)

var mcpServerScopes = []string{"collection:read", "document:read", "query:read"}

var mcpServerNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

var mcpErrNoServer = httpapi.ErrNotFound("MCP server")

func (s *AppState) mcpserversRoutes() httpapi.Routes {
	return httpapi.Routes{
		{Pattern: "GET /v1/admin/mcp-servers", Handler: s.handleListMCPServers},
		{Pattern: "POST /v1/admin/mcp-servers", Handler: s.handleCreateMCPServer},
		{Pattern: "PATCH /v1/admin/mcp-servers/{id}", Handler: s.handleUpdateMCPServer},
		{Pattern: "POST /v1/admin/mcp-servers/{id}/rotate", Handler: s.handleRotateMCPServer},
		{Pattern: "DELETE /v1/admin/mcp-servers/{id}", Handler: s.handleDeleteMCPServer},
	}
}

func mcpText(mcp map[string]any, key string) string {
	text, _ := mcp[key].(string)
	return text
}

func (k keysRow) mcpServer() model.MCPServer {
	title := mcpText(k.Permissions.MCP, "title")
	if title == "" {
		title = k.Name
	}
	serverName := mcpText(k.Permissions.MCP, "server_name")
	if serverName == "" {
		serverName = mcpDefaultName
	}
	return model.MCPServer{
		ID:         k.ID,
		Title:      title,
		ServerName: serverName,
		Collection: keysOptionalText(k.Permissions.Collection),
		KeyPrefix:  k.Prefix,
		LastUsedAt: k.LastUsedAt,
		CreatedAt:  k.CreatedAt,
		UpdatedAt:  k.UpdatedAt,
	}
}

func mcpCheckTitle(invalid *form.FieldErrors, title string) string {
	title = strings.TrimSpace(title)
	switch {
	case title == "":
		invalid.Add("title", "can't be blank")
	case utf8.RuneCountInString(title) > mcpMaxTitle:
		invalid.Add("title", "is too long (maximum is 80 characters)")
	}
	return title
}

func mcpCheckServerName(invalid *form.FieldErrors, name string) string {
	switch {
	case name == "":
		invalid.Add("server_name", "can't be blank")
	case len(name) > mcpMaxServerName:
		invalid.Add("server_name", "is too long (maximum is 60 characters)")
	case !mcpServerNamePattern.MatchString(name):
		invalid.Add("server_name", "can only have lowercase letters, digits and dashes, and must start with a letter or digit")
	}
	return name
}

func mcpServerNameTaken(name string) error {
	return httpapi.ErrMessage(http.StatusConflict, fmt.Sprintf("An MCP server named %q already exists.", name))
}

func mcpLockServerNames(ctx context.Context, tx store.Tx, owner uuid.UUID, name string, except *uuid.UUID) error {
	if _, err := tx.Exec(ctx, "SELECT 1 FROM users WHERE id = $1 FOR UPDATE", owner); err != nil {
		return err
	}
	var taken bool
	err := tx.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM api_keys
                        WHERE user_id = $1 AND permissions ? 'mcp'
                          AND permissions -> 'mcp' ->> 'server_name' = $2
                          AND ($3::uuid IS NULL OR id <> $3))`,
		owner, name, except).Scan(&taken)
	if err != nil {
		return err
	}
	if taken {
		return mcpServerNameTaken(name)
	}
	return nil
}

func mcpLockServer(ctx context.Context, tx store.Tx, id uuid.UUID, owner uuid.UUID) (keysRow, error) {
	key, err := keysScan(tx.QueryRow(ctx,
		"SELECT "+keysColumns+" FROM api_keys WHERE id = $1 AND user_id = $2 AND permissions ? 'mcp' FOR UPDATE",
		id, owner))
	if errors.Is(err, pgx.ErrNoRows) {
		return keysRow{}, mcpErrNoServer
	}
	return key, err
}

func (s *AppState) handleListMCPServers(w http.ResponseWriter, r *http.Request) error {
	p, err := admin(r)
	if err != nil {
		return err
	}
	rows, err := s.Core.Store.Read().Query(r.Context(),
		"SELECT "+keysColumns+" FROM api_keys WHERE user_id = $1 AND permissions ? 'mcp' ORDER BY created_at DESC, id DESC",
		p.UserID)
	if err != nil {
		return err
	}
	found, err := keysCollect(rows)
	if err != nil {
		return err
	}
	servers := make([]model.MCPServer, 0, len(found))
	for _, k := range found {
		servers = append(servers, k.mcpServer())
	}
	return httpapi.WriteJSON(w, http.StatusOK, model.MCPServerList{Servers: servers, Total: len(servers)})
}

func (s *AppState) handleCreateMCPServer(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, err := admin(r)
	if err != nil {
		return err
	}
	input, err := httpapi.ReadJSON[model.CreateMCPServerInput](r)
	if err != nil {
		return err
	}
	var invalid form.FieldErrors
	title := mcpCheckTitle(&invalid, input.Title)
	serverName := mcpCheckServerName(&invalid, input.ServerName)
	collection := keysCheckPinText(&invalid, "collection", input.Collection, keysMaxPinnedName)
	if err := keysCheckPinnedCollection(ctx, s.Core.Store.Read(), &invalid, collection); err != nil {
		return err
	}
	if err := invalid.Err(); err != nil {
		return err
	}
	secret := auth.NewAPIKey()
	permissions := auth.Permissions{
		Scopes:     mcpServerScopes,
		Collection: collection,
		MCP:        map[string]any{"title": title, "server_name": serverName},
	}

	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	if err := mcpLockServerNames(ctx, tx, *p.UserID, serverName, nil); err != nil {
		return err
	}
	now := store.Now()
	key, err := keysScan(tx.QueryRow(ctx,
		`INSERT INTO api_keys (user_id, name, key_digest, prefix, permissions, created_at, updated_at)
         VALUES ($1, $2, $3, $4, $5, $6, $6) RETURNING `+keysColumns,
		p.UserID, mcpKeyNamePrefix+serverName, secret.Digest, secret.Prefix, permissions.Map(), now))
	if err != nil {
		return err
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "mcp_server.create", "mcp_server", key.ID.String(),
		map[string]any{"title": title, "server_name": serverName, "collection": keysOptionalText(collection)})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.Core.Live.Changed(hub.TopicKeys)
	return keysSecretResponse(w, http.StatusCreated, model.CreatedMCPServer{MCPServer: key.mcpServer(), APIKey: secret.Secret})
}

func (s *AppState) handleUpdateMCPServer(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, err := admin(r)
	if err != nil {
		return err
	}
	id, err := usersPathID(r, "MCP server")
	if err != nil {
		return err
	}
	input, err := httpapi.ReadJSON[model.UpdateMCPServerInput](r)
	if err != nil {
		return err
	}
	var invalid form.FieldErrors
	var title, serverName string
	if input.Title != nil {
		title = mcpCheckTitle(&invalid, *input.Title)
	}
	if input.ServerName != nil {
		serverName = mcpCheckServerName(&invalid, *input.ServerName)
	}
	collection := keysCheckPinText(&invalid, "collection", input.Collection, keysMaxPinnedName)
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
	key, err := mcpLockServer(ctx, tx, id, *p.UserID)
	if err != nil {
		return err
	}
	mcp := maps.Clone(key.Permissions.MCP)
	if mcp == nil {
		mcp = map[string]any{}
	}
	fields := []string{}
	if input.Title != nil {
		mcp["title"] = title
		fields = append(fields, "title")
	}
	if input.ServerName != nil {
		if err := mcpLockServerNames(ctx, tx, *p.UserID, serverName, &id); err != nil {
			return err
		}
		mcp["server_name"] = serverName
		key.Name = mcpKeyNamePrefix + serverName
		fields = append(fields, "server_name")
	}
	if input.Collection != nil {
		key.Permissions.Collection = collection
		fields = append(fields, "collection")
	}
	key.Permissions.MCP = mcp
	if key.Permissions.Scopes == nil {
		key.Permissions.Scopes = mcpServerScopes
	}
	key, err = keysScan(tx.QueryRow(ctx,
		`UPDATE api_keys SET name = $2, permissions = $3, updated_at = $4
         WHERE id = $1 RETURNING `+keysColumns,
		id, key.Name, key.Permissions.Map(), store.Now()))
	if err != nil {
		return err
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "mcp_server.update", "mcp_server", id.String(),
		map[string]any{"server_name": mcpText(mcp, "server_name"), "fields": fields})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.Core.Live.Changed(hub.TopicKeys)
	return httpapi.WriteJSON(w, http.StatusOK, key.mcpServer())
}

func (s *AppState) handleRotateMCPServer(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, err := admin(r)
	if err != nil {
		return err
	}
	id, err := usersPathID(r, "MCP server")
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
		`UPDATE api_keys SET key_digest = $3, prefix = $4, active = true, updated_at = $5
         WHERE id = $1 AND user_id = $2 AND permissions ? 'mcp' RETURNING `+keysColumns,
		id, p.UserID, secret.Digest, secret.Prefix, store.Now()))
	if errors.Is(err, pgx.ErrNoRows) {
		return mcpErrNoServer
	}
	if err != nil {
		return err
	}
	if err := audit.Record(ctx, tx, audit.ActorFrom(r), "mcp_server.rotate", "mcp_server", id.String(), nil); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.Core.Live.Changed(hub.TopicKeys)
	return keysSecretResponse(w, http.StatusOK, model.CreatedMCPServer{MCPServer: key.mcpServer(), APIKey: secret.Secret})
}

func (s *AppState) handleDeleteMCPServer(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, err := admin(r)
	if err != nil {
		return err
	}
	id, err := usersPathID(r, "MCP server")
	if err != nil {
		return err
	}

	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	var raw map[string]any
	err = tx.QueryRow(ctx,
		"DELETE FROM api_keys WHERE id = $1 AND user_id = $2 AND permissions ? 'mcp' RETURNING permissions",
		id, p.UserID).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return mcpErrNoServer
	}
	if err != nil {
		return err
	}
	mcp := auth.ParsePermissions(raw).MCP
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "mcp_server.delete", "mcp_server", id.String(),
		map[string]any{"title": keysOptionalText(mcpText(mcp, "title")), "server_name": keysOptionalText(mcpText(mcp, "server_name"))})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.Core.Live.Changed(hub.TopicKeys)
	return httpapi.WriteJSON(w, http.StatusOK, model.Status{Status: "ok", Message: "MCP server deleted."})
}
