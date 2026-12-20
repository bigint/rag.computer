package settings

import (
	"context"
	"encoding/json/jsontext"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/vault"
)

type row struct {
	value     *string
	sealed    []byte
	updatedAt time.Time
	updatedBy *uuid.UUID
}

func readRows(ctx context.Context, db interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}) (map[string]row, error) {
	rows, err := db.Query(ctx,
		"SELECT key, value::text, secret_sealed, updated_at, updated_by FROM instance_settings")
	if err != nil {
		return nil, err
	}
	out := map[string]row{}
	var key string
	var r row
	_, err = pgx.ForEachRow(rows, []any{&key, &r.value, &r.sealed, &r.updatedAt, &r.updatedBy}, func() error {
		out[key] = r
		r = row{}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Settings) load(ctx context.Context) (*snapshot, error) {
	rows, err := readRows(ctx, s.store.Read())
	if err != nil {
		return nil, err
	}
	return s.resolve(rows), nil
}

func (s *Settings) resolve(rows map[string]row) *snapshot {
	snap := &snapshot{
		values: make(map[string]Value, len(specs)),
		plain:  make(map[string]any, len(specs)),
		loaded: time.Now(),
	}
	for i := range specs {
		spec := &specs[i]
		value := Value{Key: spec.Key, Source: SourceDefault}
		plain := spec.Default
		if spec.Kind == KindSecret {
			plain = ""
		}
		if boot, ok := s.bootstrap[spec.Key]; ok {
			plain = boot
			value.Source = SourceBootstrap
		}
		if r, ok := rows[spec.Key]; ok {
			stored, ok := s.decode(spec, r)
			if ok {
				plain = stored
				value.Source = SourceDatabase
				updatedAt := r.updatedAt
				value.UpdatedAt = &updatedAt
				value.UpdatedBy = r.updatedBy
			}
		}
		snap.plain[spec.Key] = plain
		if spec.Kind == KindSecret {
			value.HasValue = plain != ""
		} else {
			value.Value = plain
			value.HasValue = plain != nil
		}
		snap.values[spec.Key] = value
	}
	return snap
}

func (s *Settings) decode(spec *Spec, r row) (any, bool) {
	if spec.Kind == KindSecret {
		if len(r.sealed) == 0 {
			return nil, false
		}
		text, err := s.vault.OpenString(vault.BindingSetting(spec.Key), r.sealed)
		if err != nil {
			slog.Warn("settings: a stored secret doesn't open", "key", spec.Key)
			return nil, false
		}
		return text, true
	}
	if r.value == nil {
		return nil, false
	}
	value, problem := coerce(spec, jsontext.Value(*r.value))
	if problem != "" {
		slog.Warn("settings: a stored value is no longer valid; using the default", "key", spec.Key, "problem", problem)
		return nil, false
	}
	return value, true
}
