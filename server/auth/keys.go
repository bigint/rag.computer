package auth

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/store"
)

const APIKeyPrefix = "bigrag_sk_"

const APIKeyShownPrefix = len(APIKeyPrefix) + 4

const apiKeyTouchEvery = 60 * time.Second

var keyEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

type NewKey struct {
	Secret string
	Digest []byte
	Prefix string
}

func (k NewKey) String() string {
	return "NewKey(" + k.Prefix + "..)"
}

func NewAPIKey() NewKey {
	bytes := make([]byte, 32)
	_, _ = rand.Read(bytes)
	secret := APIKeyPrefix + keyEncoding.EncodeToString(bytes)
	return NewKey{Secret: secret, Digest: Digest(secret), Prefix: secret[:APIKeyShownPrefix]}
}

func BearerToken(r *http.Request) (string, bool) {
	header := r.Header.Get("Authorization")
	scheme, token, ok := strings.Cut(header, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	return strings.TrimSpace(token), true
}

type Permissions struct {
	Scopes     []string
	Collection string
	Tenant     string
	MCP        map[string]any
}

func ParsePermissions(raw map[string]any) Permissions {
	var p Permissions
	if list, ok := raw["scopes"].([]any); ok {
		p.Scopes = make([]string, 0, len(list))
		for _, item := range list {
			if scope, ok := item.(string); ok {
				p.Scopes = append(p.Scopes, scope)
			}
		}
	}
	if collection, ok := raw["collection"].(string); ok {
		p.Collection = collection
	}
	if tenant, ok := raw["tenant"].(string); ok {
		p.Tenant = tenant
	}
	if mcp, ok := raw["mcp"].(map[string]any); ok {
		p.MCP = mcp
	}
	return p
}

func (p Permissions) Map() map[string]any {
	out := map[string]any{"scopes": p.Scopes}
	if p.Collection != "" {
		out["collection"] = p.Collection
	}
	if p.Tenant != "" {
		out["tenant"] = p.Tenant
	}
	if p.MCP != nil {
		out["mcp"] = p.MCP
	}
	return out
}

func ResumeAPIKey(ctx context.Context, st *store.Store, token string) (*Principal, error) {
	if !strings.HasPrefix(token, APIKeyPrefix) {
		return nil, nil
	}
	var (
		keyID       uuid.UUID
		raw         map[string]any
		lastUsedAt  *time.Time
		userID      *uuid.UUID
		email       *string
		displayName *string
		role        *Role
		p           = Principal{Method: MethodAPIKey, Role: RoleMember}
	)
	now := store.Now()
	err := st.Read().QueryRow(ctx,
		`SELECT api_keys.id, api_keys.name, api_keys.permissions, api_keys.last_used_at,
                users.id, users.email, users.display_name, users.role
         FROM api_keys LEFT JOIN users ON users.id = api_keys.user_id
         WHERE api_keys.key_digest = $1 AND api_keys.active
           AND (api_keys.expires_at IS NULL OR api_keys.expires_at > $2)`,
		Digest(token), now).Scan(&keyID, &p.APIKeyName, &raw, &lastUsedAt, &userID, &email, &displayName, &role)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, storeError("find api key", err)
	}
	if lastUsedAt == nil || now.Sub(*lastUsedAt) >= apiKeyTouchEvery {
		_, err := st.WritePool().Exec(ctx,
			`UPDATE api_keys SET last_used_at = $1
             WHERE id = $2 AND (last_used_at IS NULL OR last_used_at <= $3)`,
			now, keyID, now.Add(-apiKeyTouchEvery))
		if err != nil {
			return nil, storeError("touch api key", err)
		}
	}
	permissions := ParsePermissions(raw)
	p.APIKeyID = &keyID
	p.UserID = userID
	if email != nil {
		p.Email = *email
	}
	if displayName != nil {
		p.DisplayName = *displayName
	}
	if role != nil {
		p.Role = *role
	}
	p.Scopes = permissions.Scopes
	p.Collection = permissions.Collection
	p.Tenant = permissions.Tenant
	p.MCP = permissions.MCP != nil
	return &p, nil
}
