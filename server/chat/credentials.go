package chat

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/settings"
	"github.com/bigint/rag.computer/server/store"
	"github.com/bigint/rag.computer/server/urlsafe"
	"github.com/bigint/rag.computer/server/vault"
)

type credentialSource string

const (
	sourceRequest  credentialSource = "request"
	sourceSaved    credentialSource = "saved chat key"
	sourceInstance credentialSource = "instance chat key"
)

type Credential struct {
	APIKey string
	Source credentialSource
}

var (
	errNoChatKey = invalid("Save an OpenAI API key in Chat settings, or pass provider_api_key with the chat request.")
	errBadSaved  = httpapi.ErrMessage(http.StatusInternalServerError,
		"The saved chat key can't be decrypted; check BIGRAG_SECRETS_KEY.")
	errInstanceKeyCustomURL = invalid("provider_base_url requires provider_api_key or a saved chat key; " +
		"the instance chat key can't be sent to a custom base URL.")
	errInstanceKeyOtherURL = invalid("The instance chat key can't be sent to a non-default chat base URL; " +
		"save a chat key in Chat settings or pass provider_api_key.")
)

func resolveProvider(requested *model.ChatProvider, fallback string) (string, error) {
	value := fallback
	if requested != nil && *requested != "" {
		value = string(*requested)
	}
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		value = string(model.ChatProviderOpenAI)
	}
	switch model.ChatProvider(value) {
	case model.ChatProviderOpenAI, model.ChatProviderOpenAICompatible:
		return value, nil
	}
	return "", invalid("Only openai and openai_compatible chat providers are supported.")
}

func (s *Service) credential(ctx context.Context, userID *uuid.UUID, requestKey *string) (Credential, error) {
	if requestKey != nil {
		if key := strings.TrimSpace(*requestKey); key != "" {
			return Credential{APIKey: key, Source: sourceRequest}, nil
		}
	}
	saved, err := s.savedKey(ctx, userID)
	if err != nil {
		return Credential{}, err
	}
	if saved != "" {
		return Credential{APIKey: saved, Source: sourceSaved}, nil
	}
	if instance := strings.TrimSpace(s.core.Settings.Secret(ctx, settings.ChatAPIKey)); instance != "" {
		return Credential{APIKey: instance, Source: sourceInstance}, nil
	}
	return Credential{}, errNoChatKey
}

func (s *Service) savedKey(ctx context.Context, userID *uuid.UUID) (string, error) {
	if userID == nil {
		return "", nil
	}
	var sealed []byte
	err := s.core.Store.Read().QueryRow(ctx,
		"SELECT chat_openai_key_sealed FROM user_preferences WHERE user_id = $1", *userID).Scan(&sealed)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read the saved chat key: %w", err)
	}
	key, err := s.core.Vault.OpenOptional(vault.BindingChatKey(*userID), sealed)
	if err != nil {
		slog.Warn("couldn't open a saved chat key", "user_id", userID.String(), "error", err.Error())
		return "", errBadSaved
	}
	return strings.TrimSpace(key), nil
}

func (s *Service) clearSavedKey(ctx context.Context, userID *uuid.UUID) {
	if userID == nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	_, err := s.core.Store.WritePool().Exec(ctx,
		`UPDATE user_preferences SET chat_openai_key_sealed = NULL, updated_at = $2
         WHERE user_id = $1 AND chat_openai_key_sealed IS NOT NULL`, *userID, store.Now())
	if err != nil {
		slog.Warn("couldn't clear a rejected chat key", "user_id", userID.String(), "error", err.Error())
	}
}

func (s *Service) baseURL(ctx context.Context, requested *string) (string, error) {
	candidate := s.core.Settings.String(ctx, settings.ChatBaseURL)
	if requested != nil {
		candidate = *requested
	}
	if strings.TrimSpace(candidate) == "" {
		return "", nil
	}
	normalized, err := s.policy(ctx).Check(ctx, candidate)
	if err != nil {
		var unsafe *urlsafe.Error
		if errors.As(err, &unsafe) {
			return "", invalid(unsafe.Message)
		}
		return "", err
	}
	return normalized, nil
}

func guardInstanceKey(credential Credential, baseURL string, requestedBaseURL *string) error {
	if credential.Source != sourceInstance {
		return nil
	}
	if requestedBaseURL != nil {
		return errInstanceKeyCustomURL
	}
	if baseURL != "" && !isDefaultBaseURL(baseURL) {
		return errInstanceKeyOtherURL
	}
	return nil
}

func isDefaultBaseURL(raw string) bool {
	normalized, err := urlsafe.NormalizeRoot(raw)
	return err == nil && normalized == defaultBaseURL
}
