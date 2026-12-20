package audit

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"github.com/bigint/rag.computer/server/auth"
	"github.com/bigint/rag.computer/server/store"
)

const maxUserAgent = 512

type Actor struct {
	UserID    *uuid.UUID
	Email     string
	APIKeyID  *uuid.UUID
	IP        string
	UserAgent string
}

func ActorFrom(r *http.Request) Actor {
	actor := Actor{IP: ClientIP(r), UserAgent: truncate(r.UserAgent(), maxUserAgent)}
	if p := auth.From(r.Context()); p != nil {
		actor.UserID = p.UserID
		actor.Email = p.Email
		actor.APIKeyID = p.APIKeyID
	}
	return actor
}

func (a Actor) As(userID *uuid.UUID, email string) Actor {
	a.UserID = userID
	a.Email = email
	a.APIKeyID = nil
	return a
}

func Record(ctx context.Context, db store.DB, a Actor, action string, resourceType string, resourceID string, metadata map[string]any) error {
	if metadata == nil {
		metadata = map[string]any{}
	}
	_, err := db.Exec(ctx,
		`INSERT INTO audit_log (actor_id, actor_email, api_key_id, action, resource_type, resource_id,
                                metadata, ip, user_agent, created_at)
         VALUES ($1, NULLIF($2, ''), $3, $4, $5, NULLIF($6, ''), $7, NULLIF($8, ''), NULLIF($9, ''), $10)`,
		a.UserID, a.Email, a.APIKeyID, action, resourceType, resourceID,
		metadata, a.IP, a.UserAgent, store.Now())
	return err
}

func RecordAlone(ctx context.Context, st *store.Store, a Actor, action string, resourceType string, resourceID string, metadata map[string]any) error {
	tx, err := st.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	if err := Record(ctx, tx, a, action, resourceType, resourceID, metadata); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func truncate(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	cut := limit
	for cut > 0 && text[cut]&0xC0 == 0x80 {
		cut--
	}
	return text[:cut]
}
