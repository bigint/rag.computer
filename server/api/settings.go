package api

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"net/http"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/audit"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/hub"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/store"
)

func (s *AppState) settingsRoutes() httpapi.Routes {
	return httpapi.Routes{
		{Pattern: "GET /v1/admin/settings", Handler: s.handleSettings},
		{Pattern: "PUT /v1/admin/settings", Handler: s.handlePutSettings},
		{Pattern: "POST /v1/admin/settings/test", Handler: s.handleTestSettings},
		{Pattern: "POST /v1/admin/settings/reset", Handler: s.handleResetSettings},
		{Pattern: "POST /v1/admin/settings/embedding-cache/purge", Handler: s.handlePurgeEmbeddingCache},
	}
}

func (s *AppState) settingsList(ctx context.Context) (model.SettingsList, error) {
	values, err := s.Core.Settings.Values(ctx)
	if err != nil {
		return model.SettingsList{}, err
	}
	return model.SettingsList{Specs: s.Core.Settings.Specs(), Values: values}, nil
}

func (s *AppState) handleSettings(w http.ResponseWriter, r *http.Request) error {
	if _, err := admin(r); err != nil {
		return err
	}
	list, err := s.settingsList(r.Context())
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, list)
}

func (s *AppState) handlePutSettings(w http.ResponseWriter, r *http.Request) error {
	p, err := admin(r)
	if err != nil {
		return err
	}
	input, err := httpapi.ReadJSON[model.SettingsUpdate](r)
	if err != nil {
		return err
	}
	if err := s.Core.Settings.Validate(input.Values).Err(); err != nil {
		return err
	}
	ctx := r.Context()
	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	before, err := settingRows(ctx, tx)
	if err != nil {
		return err
	}
	if err := s.Core.Settings.Put(ctx, tx, p.UserID, input.Values); err != nil {
		return err
	}
	after, err := settingRows(ctx, tx)
	if err != nil {
		return err
	}
	changed := changedSettings(before, after)
	if len(changed) > 0 {
		err := audit.Record(ctx, tx, audit.ActorFrom(r), "instance_settings.update", "instance_settings", "instance",
			map[string]any{"keys": changed})
		if err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	if len(changed) > 0 {
		s.Core.Live.Changed(hub.TopicSettings)
	}
	list, err := s.settingsList(ctx)
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, list)
}

func (s *AppState) handleTestSettings(w http.ResponseWriter, r *http.Request) error {
	if _, err := admin(r); err != nil {
		return err
	}
	input, err := httpapi.ReadJSON[model.SettingsUpdate](r)
	if err != nil {
		return err
	}
	if err := s.Core.Settings.Validate(input.Values).Err(); err != nil {
		return err
	}
	checked := slices.Collect(maps.Keys(input.Values))
	slices.Sort(checked)
	if checked == nil {
		checked = []string{}
	}
	return httpapi.WriteJSON(w, http.StatusOK, model.SettingsTestResult{
		Status:  "ok",
		Checked: checked,
		Message: "These settings are valid.",
	})
}

func (s *AppState) handleResetSettings(w http.ResponseWriter, r *http.Request) error {
	if _, err := admin(r); err != nil {
		return err
	}
	input, err := httpapi.ReadJSON[model.SettingsReset](r)
	if err != nil {
		return err
	}
	keys := input.Keys
	if len(keys) == 0 {
		for _, spec := range s.Core.Settings.Specs() {
			keys = append(keys, spec.Key)
		}
	}
	ctx := r.Context()
	tx, err := s.Core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	if err := s.Core.Settings.Reset(ctx, tx, input.Keys); err != nil {
		return err
	}
	err = audit.Record(ctx, tx, audit.ActorFrom(r), "instance_settings.reset", "instance_settings", "instance",
		map[string]any{"keys": keys})
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.Core.Live.Changed(hub.TopicSettings)
	return httpapi.WriteJSON(w, http.StatusOK, model.Status{Status: "ok", Message: "Settings reset."})
}

func (s *AppState) handlePurgeEmbeddingCache(w http.ResponseWriter, r *http.Request) error {
	if _, err := admin(r); err != nil {
		return err
	}
	ctx := r.Context()
	purged, err := s.Embed.PurgeCache(ctx)
	if err != nil {
		return err
	}
	err = audit.RecordAlone(ctx, s.Core.Store, audit.ActorFrom(r), "embedding_cache.purge", "embedding_cache",
		"embedding_cache", map[string]any{"purged": purged})
	if err != nil {
		return err
	}
	return httpapi.WriteJSON(w, http.StatusOK, model.Status{
		Status:  "ok",
		Message: fmt.Sprintf("Purged %d embedding cache rows.", purged),
	})
}

type settingRow struct {
	value  *string
	sealed []byte
}

func settingRows(ctx context.Context, tx store.Tx) (map[string]settingRow, error) {
	rows, err := tx.Query(ctx, "SELECT key, value::text, secret_sealed FROM instance_settings")
	if err != nil {
		return nil, err
	}
	out := map[string]settingRow{}
	var (
		key string
		row settingRow
	)
	_, err = pgx.ForEachRow(rows, []any{&key, &row.value, &row.sealed}, func() error {
		out[key] = row
		row = settingRow{}
		return nil
	})
	return out, err
}

func changedSettings(before, after map[string]settingRow) []string {
	keys := maps.Clone(before)
	maps.Copy(keys, after)
	changed := []string{}
	for _, key := range slices.Sorted(maps.Keys(keys)) {
		old, hadOld := before[key]
		current, hasCurrent := after[key]
		if hadOld != hasCurrent || !sameSetting(old, current) {
			changed = append(changed, key)
		}
	}
	return changed
}

func sameSetting(a, b settingRow) bool {
	if (a.value == nil) != (b.value == nil) {
		return false
	}
	if a.value != nil && *a.value != *b.value {
		return false
	}
	return bytes.Equal(a.sealed, b.sealed)
}
