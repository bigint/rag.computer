package settings

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"maps"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/store"
	"github.com/bigint/rag.computer/server/vault"
)

func (s *Settings) Validate(values map[string]jsontext.Value) form.FieldErrors {
	var invalid form.FieldErrors
	for _, key := range slices.Sorted(maps.Keys(values)) {
		spec, ok := s.byKey[key]
		if !ok {
			invalid.Add(key, "isn't a setting")
			continue
		}
		if _, problem := coerce(spec, values[key]); problem != "" {
			invalid.Add(key, problem)
		}
	}
	return invalid
}

func (s *Settings) Put(ctx context.Context, tx pgx.Tx, actor *uuid.UUID, values map[string]jsontext.Value) error {
	if err := s.Validate(values).Err(); err != nil {
		return err
	}
	rows, err := readRows(ctx, tx)
	if err != nil {
		return err
	}
	now := store.Now()
	changed := false
	for _, key := range slices.Sorted(maps.Keys(values)) {
		spec := s.byKey[key]
		value, _ := coerce(spec, values[key])
		existing, exists := rows[key]
		if spec.Kind == KindSecret {
			text := value.(string)
			if text == "" {
				if !exists {
					continue
				}
				if _, err := tx.Exec(ctx, "DELETE FROM instance_settings WHERE key = $1", key); err != nil {
					return err
				}
				changed = true
				continue
			}
			sealed := s.vault.SealString(vault.BindingSetting(key), text)
			if err := upsert(ctx, tx, key, nil, sealed, actor, now); err != nil {
				return err
			}
			changed = true
			continue
		}
		encoded := encode(value)
		if !exists && bytes.Equal(encoded, encode(spec.Default)) {
			continue
		}
		if exists && existing.value != nil {
			if stored, problem := coerce(spec, jsontext.Value(*existing.value)); problem == "" && bytes.Equal(encode(stored), encoded) {
				continue
			}
		}
		if err := upsert(ctx, tx, key, encoded, nil, actor, now); err != nil {
			return err
		}
		changed = true
	}
	if !changed {
		return nil
	}
	return s.announce(ctx, tx)
}

func (s *Settings) Reset(ctx context.Context, tx pgx.Tx, keys []string) error {
	var invalid form.FieldErrors
	for _, key := range keys {
		if _, ok := s.byKey[key]; !ok {
			invalid.Add(key, "isn't a setting")
		}
	}
	if err := invalid.Err(); err != nil {
		return err
	}
	var err error
	if len(keys) == 0 {
		_, err = tx.Exec(ctx, "DELETE FROM instance_settings")
	} else {
		_, err = tx.Exec(ctx, "DELETE FROM instance_settings WHERE key = ANY($1)", keys)
	}
	if err != nil {
		return err
	}
	return s.announce(ctx, tx)
}

func upsert(ctx context.Context, tx pgx.Tx, key string, value []byte, sealed []byte, actor *uuid.UUID, now time.Time) error {
	var text *string
	if value != nil {
		encoded := string(value)
		text = &encoded
	}
	_, err := tx.Exec(ctx, `
INSERT INTO instance_settings (key, value, secret_sealed, updated_by, created_at, updated_at)
VALUES ($1, $2::jsonb, $3, $4, $5, $5)
ON CONFLICT (key) DO UPDATE
SET value = EXCLUDED.value, secret_sealed = EXCLUDED.secret_sealed,
    updated_by = EXCLUDED.updated_by, updated_at = EXCLUDED.updated_at`,
		key, text, sealed, actor, now)
	return err
}

func (s *Settings) announce(ctx context.Context, tx pgx.Tx) error {
	if _, err := tx.Exec(ctx, "SELECT pg_notify($1, '')", Channel); err != nil {
		return err
	}
	s.forget()
	return nil
}
