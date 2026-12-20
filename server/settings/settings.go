package settings

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/bigint/rag.computer/server/config"
	"github.com/bigint/rag.computer/server/store"
	"github.com/bigint/rag.computer/server/vault"
)

const Channel = "bigrag_settings"

const freshFor = 5 * time.Second

type Source string

const (
	SourceDatabase  Source = "database"
	SourceBootstrap Source = "bootstrap"
	SourceDefault   Source = "default"
)

type Value struct {
	Key       string     `json:"key"`
	Value     any        `json:"value"`
	HasValue  bool       `json:"has_value"`
	Source    Source     `json:"source"`
	UpdatedAt *time.Time `json:"updated_at"`
	UpdatedBy *uuid.UUID `json:"updated_by"`
}

type Settings struct {
	store     *store.Store
	vault     *vault.Vault
	bootstrap map[string]any
	byKey     map[string]*Spec

	mu       sync.Mutex
	snapshot *snapshot
}

type snapshot struct {
	values map[string]Value
	plain  map[string]any
	loaded time.Time
}

func New(st *store.Store, v *vault.Vault, cfg config.Config) *Settings {
	byKey := make(map[string]*Spec, len(specs))
	for i := range specs {
		byKey[specs[i].Key] = &specs[i]
	}
	bootstrap := map[string]any{}
	if cfg.EmbeddingAPIKey != "" {
		bootstrap[EmbeddingAPIKey] = cfg.EmbeddingAPIKey
	}
	if cfg.ChatAPIKey != "" {
		bootstrap[ChatAPIKey] = cfg.ChatAPIKey
	}
	return &Settings{store: st, vault: v, bootstrap: bootstrap, byKey: byKey}
}

func (s *Settings) Specs() []Spec {
	return slices.Clone(specs)
}

func (s *Settings) Bool(ctx context.Context, key string) bool {
	return s.get(ctx, key, KindBool).(bool)
}

func (s *Settings) Int(ctx context.Context, key string) int {
	return s.get(ctx, key, KindInt).(int)
}

func (s *Settings) Float(ctx context.Context, key string) float64 {
	return s.get(ctx, key, KindFloat).(float64)
}

func (s *Settings) String(ctx context.Context, key string) string {
	value := s.get(ctx, key, KindString, KindSelect)
	if value == nil {
		return ""
	}
	return value.(string)
}

func (s *Settings) Strings(ctx context.Context, key string) []string {
	return slices.Clone(s.get(ctx, key, KindStringList).([]string))
}

func (s *Settings) Ints(ctx context.Context, key string) []int {
	return slices.Clone(s.get(ctx, key, KindIntList).([]int))
}

func (s *Settings) Secret(ctx context.Context, key string) string {
	value := s.get(ctx, key, KindSecret)
	if value == nil {
		return ""
	}
	return value.(string)
}

func (s *Settings) get(ctx context.Context, key string, kinds ...Kind) any {
	spec, ok := s.byKey[key]
	if !ok || !slices.Contains(kinds, spec.Kind) {
		panic(fmt.Sprintf("settings: %q isn't a %v setting", key, kinds))
	}
	return s.current(ctx).plain[key]
}

func (s *Settings) current(ctx context.Context) *snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.snapshot != nil && time.Since(s.snapshot.loaded) < freshFor {
		return s.snapshot
	}
	loaded, err := s.load(ctx)
	if err != nil {
		if s.snapshot != nil {
			slog.Warn("settings: couldn't reload; using the last values", "error", err.Error())
			return s.snapshot
		}
		slog.Warn("settings: couldn't load; using defaults", "error", err.Error())
		return s.resolve(nil)
	}
	s.snapshot = loaded
	return loaded
}

func (s *Settings) Values(ctx context.Context) (map[string]Value, error) {
	loaded, err := s.load(ctx)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.snapshot = loaded
	s.mu.Unlock()
	out := make(map[string]Value, len(loaded.values))
	for key, value := range loaded.values {
		out[key] = value
	}
	return out, nil
}

func (s *Settings) forget() {
	s.mu.Lock()
	s.snapshot = nil
	s.mu.Unlock()
}

func (s *Settings) Run(ctx context.Context) {
	for {
		signals, err := s.store.Listen(ctx, Channel)
		if err == nil {
			for range signals {
				s.forget()
			}
		} else if ctx.Err() == nil {
			slog.Warn("settings: couldn't listen for changes", "error", err.Error())
		}
		if ctx.Err() != nil {
			return
		}
		timer := time.NewTimer(time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}
