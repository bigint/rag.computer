package api

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/auth"
	"github.com/bigint/rag.computer/server/form"
	"github.com/bigint/rag.computer/server/httpapi"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/store"
)

type keysRow struct {
	ID          uuid.UUID
	Name        string
	Prefix      string
	Active      bool
	Permissions auth.Permissions
	LastUsedAt  *time.Time
	ExpiresAt   *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func keysScan(row pgx.Row) (keysRow, error) {
	var k keysRow
	var raw map[string]any
	err := row.Scan(&k.ID, &k.Name, &k.Prefix, &k.Active, &raw, &k.LastUsedAt, &k.ExpiresAt, &k.CreatedAt, &k.UpdatedAt)
	k.Permissions = auth.ParsePermissions(raw)
	return k, err
}

func keysCollect(rows pgx.Rows) ([]keysRow, error) {
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (keysRow, error) { return keysScan(row) })
}

func keysOptionalText(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}

func (k keysRow) apiKey() model.APIKey {
	scopes := k.Permissions.Scopes
	if scopes == nil {
		scopes = []string{}
	}
	return model.APIKey{
		ID:         k.ID,
		Name:       k.Name,
		Prefix:     k.Prefix,
		Active:     k.Active,
		Scopes:     scopes,
		Collection: keysOptionalText(k.Permissions.Collection),
		Tenant:     keysOptionalText(k.Permissions.Tenant),
		LastUsedAt: k.LastUsedAt,
		ExpiresAt:  k.ExpiresAt,
		CreatedAt:  k.CreatedAt,
		UpdatedAt:  k.UpdatedAt,
	}
}

func keysCheckScopes(invalid *form.FieldErrors, scopes []string) []string {
	for _, scope := range scopes {
		if problem := auth.ScopeProblem(scope); problem != "" {
			invalid.Add("scopes", problem)
		}
	}
	if len(scopes) == 0 {
		return slices.Clone(auth.DefaultScopes)
	}
	return scopes
}

func keysCheckName(invalid *form.FieldErrors, name string) string {
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		invalid.Add("name", "can't be blank")
	case utf8.RuneCountInString(name) > keysMaxName:
		invalid.Add("name", "is too long (maximum is 80 characters)")
	}
	return name
}

func keysCheckPinText(invalid *form.FieldErrors, field string, value *string, limit int) string {
	if value == nil {
		return ""
	}
	text := strings.TrimSpace(*value)
	if utf8.RuneCountInString(text) > limit {
		invalid.Add(field, "is too long")
	}
	return text
}

func keysCheckPinnedCollection(ctx context.Context, db store.DB, invalid *form.FieldErrors, name string) error {
	if name == "" {
		return nil
	}
	exists, err := usersCollectionExists(ctx, db, name)
	if err != nil {
		return err
	}
	if !exists {
		invalid.Add("collection", "doesn't name a collection")
	}
	return nil
}

func keysSecretResponse(w http.ResponseWriter, status int, body any) error {
	w.Header().Set("Cache-Control", "no-store")
	return httpapi.WriteJSON(w, status, body)
}
