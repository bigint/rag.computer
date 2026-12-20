package idempotency

import (
	"bytes"
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/store"
)

type state int

const (
	stateClaimed state = iota
	stateInFlight
	stateOneTime
	stateMismatch
	stateReplay
)

type entry struct {
	principal string
	key       string
	method    string
	path      string
	body      []byte
}

type record struct {
	state       state
	bodyDigest  []byte
	status      int
	response    []byte
	contentType string
	createdAt   time.Time
	completed   bool
	completedAt time.Time
}

type ledger struct {
	store *store.Store
}

const claimAttempts = 3

func (l ledger) claim(ctx context.Context, e entry) (record, error) {
	db := l.store.WritePool()
	for range claimAttempts {
		now := store.Now()
		tag, err := db.Exec(ctx, `INSERT INTO idempotency_keys (principal_key, key, method, path, body_digest, created_at)
VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (principal_key, key) DO NOTHING`,
			e.principal, e.key, e.method, e.path, e.body, now)
		if err != nil {
			return record{}, err
		}
		if tag.RowsAffected() == 1 {
			return record{state: stateClaimed}, nil
		}
		found, err := l.find(ctx, e)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return record{}, err
		}
		if !found.expired(now) {
			found.state = found.judge(e)
			return found, nil
		}
		tag, err = db.Exec(ctx, `UPDATE idempotency_keys
SET method = $3, path = $4, body_digest = $5, status = NULL, response = NULL, content_type = NULL,
    created_at = $6, completed_at = NULL
WHERE principal_key = $1 AND key = $2 AND created_at = $7`,
			e.principal, e.key, e.method, e.path, e.body, now, found.createdAt)
		if err != nil {
			return record{}, err
		}
		if tag.RowsAffected() == 1 {
			return record{state: stateClaimed}, nil
		}
	}
	return record{state: stateInFlight}, nil
}

func (l ledger) find(ctx context.Context, e entry) (record, error) {
	var (
		found       record
		status      *int32
		contentType *string
		completedAt *time.Time
	)
	err := l.store.WritePool().QueryRow(ctx, `SELECT body_digest, status, response, content_type, created_at, completed_at
FROM idempotency_keys WHERE principal_key = $1 AND key = $2`, e.principal, e.key).
		Scan(&found.bodyDigest, &status, &found.response, &contentType, &found.createdAt, &completedAt)
	if err != nil {
		return found, err
	}
	if status != nil {
		found.completed = true
		found.status = int(*status)
	}
	if contentType != nil {
		found.contentType = *contentType
	}
	if completedAt != nil {
		found.completedAt = *completedAt
	} else {
		found.completedAt = found.createdAt
	}
	return found, nil
}

func (r record) expired(now time.Time) bool {
	if !r.completed {
		return now.Sub(r.createdAt) >= inFlightFor
	}
	return now.Sub(r.completedAt) >= keepFor
}

func (r record) judge(e entry) state {
	switch {
	case !r.completed:
		return stateInFlight
	case r.response == nil:
		return stateOneTime
	case !bytes.Equal(r.bodyDigest, e.body):
		return stateMismatch
	}
	return stateReplay
}

func (l ledger) settle(ctx context.Context, e entry, o outcome, oneTime bool) error {
	db := l.store.WritePool()
	var err error
	switch {
	case o.succeeded() && oneTime:
		_, err = db.Exec(ctx, `UPDATE idempotency_keys SET status = $3, response = NULL, content_type = NULL,
    completed_at = $4 WHERE principal_key = $1 AND key = $2`, e.principal, e.key, o.status, store.Now())
	case o.succeeded() && o.replayable:
		_, err = db.Exec(ctx, `UPDATE idempotency_keys SET status = $3, response = $4, content_type = NULLIF($5, ''),
    completed_at = $6 WHERE principal_key = $1 AND key = $2`,
			e.principal, e.key, o.status, o.body, o.contentType, store.Now())
	default:
		_, err = db.Exec(ctx, "DELETE FROM idempotency_keys WHERE principal_key = $1 AND key = $2 AND status IS NULL",
			e.principal, e.key)
	}
	return err
}
