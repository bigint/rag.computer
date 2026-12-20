package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/store"
)

const CookieName = "bigrag_session"

const SessionLifetime = 168 * time.Hour

const sessionTouchEvery = time.Hour

type Token struct {
	value string
}

func (t Token) String() string {
	return "Token(..)"
}

func newToken() Token {
	bytes := make([]byte, 32)
	_, _ = rand.Read(bytes)
	return Token{value: base64.RawURLEncoding.EncodeToString(bytes)}
}

func Digest(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func SessionToken(r *http.Request) (string, bool) {
	c, err := r.Cookie(CookieName)
	if err != nil || c.Value == "" {
		return "", false
	}
	return c.Value, true
}

type Session struct {
	ID        uuid.UUID
	Token     Token
	ExpiresAt time.Time
}

func StartSession(ctx context.Context, db store.DB, userID uuid.UUID) (Session, error) {
	token := newToken()
	now := store.Now()
	expires := now.Add(SessionLifetime)
	var id uuid.UUID
	err := db.QueryRow(ctx,
		`INSERT INTO sessions (user_id, token_digest, created_at, last_used_at, expires_at)
         VALUES ($1, $2, $3, $3, $4) RETURNING id`,
		userID, Digest(token.value), now, expires).Scan(&id)
	if err != nil {
		return Session{}, storeError("start session", err)
	}
	return Session{ID: id, Token: token, ExpiresAt: expires}, nil
}

func ResumeSession(ctx context.Context, st *store.Store, token string) (*Principal, error) {
	if token == "" {
		return nil, nil
	}
	var (
		sessionID  uuid.UUID
		userID     uuid.UUID
		lastUsedAt time.Time
		p          = Principal{Method: MethodSession}
	)
	now := store.Now()
	err := st.Read().QueryRow(ctx,
		`SELECT sessions.id, sessions.last_used_at, users.id, users.email, users.display_name, users.role
         FROM sessions JOIN users ON users.id = sessions.user_id
         WHERE sessions.token_digest = $1 AND sessions.expires_at > $2`,
		Digest(token), now).Scan(&sessionID, &lastUsedAt, &userID, &p.Email, &p.DisplayName, &p.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, storeError("find session", err)
	}
	if now.Sub(lastUsedAt) > sessionTouchEvery {
		_, err := st.WritePool().Exec(ctx, "UPDATE sessions SET last_used_at = $1 WHERE id = $2", now, sessionID)
		if err != nil {
			return nil, storeError("touch session", err)
		}
	}
	p.UserID = &userID
	p.SessionID = &sessionID
	return &p, nil
}

func EndSession(ctx context.Context, db store.DB, id uuid.UUID) error {
	if _, err := db.Exec(ctx, "DELETE FROM sessions WHERE id = $1", id); err != nil {
		return storeError("end session", err)
	}
	return nil
}

func EndUserSessions(ctx context.Context, db store.DB, userID uuid.UUID) error {
	if _, err := db.Exec(ctx, "DELETE FROM sessions WHERE user_id = $1", userID); err != nil {
		return storeError("end sessions", err)
	}
	return nil
}

func DeleteExpiredSessions(ctx context.Context, db store.DB) (int64, error) {
	done, err := db.Exec(ctx, "DELETE FROM sessions WHERE expires_at <= $1", store.Now())
	if err != nil {
		return 0, storeError("delete expired sessions", err)
	}
	return done.RowsAffected(), nil
}
