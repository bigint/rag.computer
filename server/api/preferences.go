package api

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/embed"
	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/settings"
	"github.com/bigint/rag.computer/server/store"
	"github.com/bigint/rag.computer/server/urlsafe"
	"github.com/bigint/rag.computer/server/vault"
)

const (
	prefsChat            = "chat"
	prefsOpenAIKey       = "openai_key"
	prefsHasOpenAIKey    = "has_openai_key"
	prefsOpenAIKeyField  = "chat.openai_key"
	prefsKeyRejectedText = "was rejected by the chat provider; check the chat provider and base URL settings, then try again"
)

type prefsKeyChange int

const (
	prefsKeyKept prefsKeyChange = iota
	prefsKeySet
	prefsKeyCleared
)

func (s *AppState) preferencesRoutes() httpapi.Routes {
	return httpapi.Routes{
		{Pattern: "GET /v1/auth/preferences", Handler: s.handleGetPreferences},
		{Pattern: "PUT /v1/auth/preferences", Handler: s.handlePutPreferences},
	}
}

func prefsPublic(data map[string]any, hasChatKey bool) model.Preferences {
	out := maps.Clone(data)
	if out == nil {
		out = map[string]any{}
	}
	if hasChatKey {
		chat, _ := out[prefsChat].(map[string]any)
		chat = maps.Clone(chat)
		if chat == nil {
			chat = map[string]any{}
		}
		chat[prefsHasOpenAIKey] = true
		out[prefsChat] = chat
	}
	return model.Preferences{Data: out}
}

func prefsMerge(left, right map[string]any) map[string]any {
	out := maps.Clone(left)
	if out == nil {
		out = map[string]any{}
	}
	for key, value := range right {
		existing, leftIsObject := out[key].(map[string]any)
		incoming, rightIsObject := value.(map[string]any)
		if leftIsObject && rightIsObject {
			out[key] = prefsMerge(existing, incoming)
			continue
		}
		out[key] = value
	}
	return out
}

func prefsSplitChatKey(incoming map[string]any) (map[string]any, prefsKeyChange, string, error) {
	chat, ok := incoming[prefsChat].(map[string]any)
	if !ok {
		return incoming, prefsKeyKept, "", nil
	}
	raw, present := chat[prefsOpenAIKey]
	chat = maps.Clone(chat)
	delete(chat, prefsOpenAIKey)
	delete(chat, prefsHasOpenAIKey)
	out := maps.Clone(incoming)
	out[prefsChat] = chat
	if !present {
		return out, prefsKeyKept, "", nil
	}
	switch value := raw.(type) {
	case nil:
		return out, prefsKeyCleared, "", nil
	case string:
		key := strings.TrimSpace(value)
		if key == "" {
			return out, prefsKeyCleared, "", nil
		}
		return out, prefsKeySet, key, nil
	}
	return nil, prefsKeyKept, "", form.Invalid(prefsOpenAIKeyField, "must be a string")
}

func (s *AppState) prefsVerifyChatKey(ctx context.Context, key string) error {
	runtime := s.Core.Settings
	policy := urlsafe.Policy{
		Allowlist:    runtime.Strings(ctx, settings.AllowedChatBaseURLs),
		AllowPrivate: runtime.Bool(ctx, settings.AllowPrivateChatBaseURLs),
	}
	err := embed.VerifyWith(ctx, policy, runtime.String(ctx, settings.ChatProvider), "", key,
		strings.TrimSpace(runtime.String(ctx, settings.ChatBaseURL)))
	var rejected *embed.CredentialError
	if errors.As(err, &rejected) {
		return form.Invalid(prefsOpenAIKeyField, prefsKeyRejectedText)
	}
	return err
}

func prefsRead(ctx context.Context, db store.DB, userID uuid.UUID, lock bool) (map[string]any, []byte, error) {
	sql := "SELECT data, chat_openai_key_sealed FROM user_preferences WHERE user_id = $1"
	if lock {
		sql += " FOR UPDATE"
	}
	var data map[string]any
	var sealed []byte
	err := db.QueryRow(ctx, sql, userID).Scan(&data, &sealed)
	if errors.Is(err, pgx.ErrNoRows) {
		return map[string]any{}, nil, nil
	}
	return data, sealed, err
}

func (s *AppState) handleGetPreferences(w http.ResponseWriter, r *http.Request) error {
	p, err := sessionOnly(r)
	if err != nil {
		return err
	}
	data, sealed, err := prefsRead(r.Context(), s.Core.Store.Read(), *p.UserID, false)
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, prefsPublic(data, sealed != nil))
}

func (s *AppState) handlePutPreferences(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	p, err := sessionOnly(r)
	if err != nil {
		return err
	}
	body, err := httpapi.ReadJSON[map[string]any](r)
	if err != nil {
		return err
	}
	incoming, ok := body["data"].(map[string]any)
	if !ok {
		incoming = body
	}
	incoming, change, chatKey, err := prefsSplitChatKey(incoming)
	if err != nil {
		return err
	}
	if change == prefsKeySet {
		if err := s.prefsVerifyChatKey(ctx, chatKey); err != nil {
			return err
		}
	}

	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	existing, sealed, err := prefsRead(ctx, tx, *p.UserID, true)
	if err != nil {
		return err
	}
	switch change {
	case prefsKeySet:
		sealed = s.Core.Vault.SealString(vault.BindingChatKey(*p.UserID), chatKey)
	case prefsKeyCleared:
		sealed = nil
	}
	var stored map[string]any
	err = tx.QueryRow(ctx,
		`INSERT INTO user_preferences (user_id, data, chat_openai_key_sealed, updated_at)
         VALUES ($1, $2, $3, $4)
         ON CONFLICT (user_id) DO UPDATE
         SET data = EXCLUDED.data, chat_openai_key_sealed = EXCLUDED.chat_openai_key_sealed,
             updated_at = EXCLUDED.updated_at
         RETURNING data`,
		*p.UserID, prefsMerge(existing, incoming), sealed, store.Now()).Scan(&stored)
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, prefsPublic(stored, sealed != nil))
}
