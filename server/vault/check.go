package vault

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/store"
)

var check = []byte("bigrag secrets key")

var ErrWrongKey = errors.New(
	"BIGRAG_SECRETS_KEY is not the key these records were sealed with: " +
		"restore the key this database was first started with",
)

func keyCheckError(err error) error {
	return fmt.Errorf("check BIGRAG_SECRETS_KEY: %w", err)
}

func CheckKey(ctx context.Context, s *store.Store, v *Vault) error {
	var sealed []byte
	err := s.Read().QueryRow(ctx, "SELECT value FROM vault_check WHERE id = 1").Scan(&sealed)
	switch {
	case err == nil:
		value, err := v.Open(bindingKeyCheck, sealed)
		if err != nil || !bytes.Equal(value, check) {
			return ErrWrongKey
		}
		return nil
	case !errors.Is(err, pgx.ErrNoRows):
		return keyCheckError(err)
	}
	tx, err := s.Write(ctx)
	if err != nil {
		return keyCheckError(err)
	}
	defer tx.Rollback(context.Background())
	_, err = tx.Exec(ctx,
		"INSERT INTO vault_check (id, value) VALUES (1, $1) ON CONFLICT (id) DO NOTHING",
		v.Seal(bindingKeyCheck, check))
	if err != nil {
		return keyCheckError(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return keyCheckError(err)
	}
	return CheckKey(ctx, s, v)
}
