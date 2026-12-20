package webhooks

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/bigint/rag.computer/server/core"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/store"
	"github.com/bigint/rag.computer/server/vault"
)

const Channel = "webhooks"

const secretPrefix = "whsec_"

type Service struct {
	core  *core.Core
	mu    sync.Mutex
	gates map[uuid.UUID]chan struct{}
}

func New(c *core.Core) *Service {
	return &Service{core: c, gates: map[uuid.UUID]chan struct{}{}}
}

func Valid(event string) bool {
	return slices.Contains(model.WebhookEvents, model.WebhookEvent(event))
}

func Supported(events []string) []string {
	kept := make([]string, 0, len(events))
	for _, event := range events {
		if Valid(event) {
			kept = append(kept, event)
		}
	}
	return kept
}

func NewSecret() string {
	raw := make([]byte, 32)
	_, _ = rand.Read(raw)
	return secretPrefix + base64.RawURLEncoding.EncodeToString(raw)
}

func secretBinding(id uuid.UUID) vault.Binding {
	return vault.Bind("webhook", id.String(), "secret")
}

func (s *Service) SealSecret(id uuid.UUID, secret string) []byte {
	return s.core.Vault.SealString(secretBinding(id), secret)
}

func (s *Service) OpenSecret(id uuid.UUID, sealed []byte) (string, error) {
	return s.core.Vault.OpenString(secretBinding(id), sealed)
}

func Payload(event, collection string, data any, at time.Time) map[string]any {
	if data == nil {
		data = map[string]any{}
	}
	var named any
	if collection != "" {
		named = collection
	}
	return map[string]any{
		"event":      event,
		"timestamp":  Timestamp(at),
		"collection": named,
		"data":       data,
	}
}

func Timestamp(at time.Time) string {
	return at.UTC().Format("2006-01-02T15:04:05.000000+00:00")
}

func (s *Service) Emit(ctx context.Context, db store.DB, event, collection string, data any) error {
	if !Valid(event) {
		return fmt.Errorf("webhooks: %q isn't a webhook event", event)
	}
	now := time.Now()
	tag, err := db.Exec(ctx,
		`INSERT INTO webhook_deliveries (webhook_id, event, payload, created_at)
         SELECT id, $1, $2, $3 FROM webhooks
         WHERE active AND $1 = ANY (events)
           AND (collections IS NULL OR cardinality(collections) = 0 OR $4 = ANY (collections))`,
		event, Payload(event, collection, data, now), store.Now(), collection)
	if err != nil {
		return fmt.Errorf("queue webhook deliveries: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil
	}
	if _, err := db.Exec(ctx, "SELECT pg_notify($1, '')", Channel); err != nil {
		return fmt.Errorf("wake the webhook worker: %w", err)
	}
	return nil
}
