package store

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha512"
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

const migrateLock int64 = 0x6269_6772_6167_5f6d

const createMigrationsTable = `
CREATE TABLE IF NOT EXISTS schema_migrations (
    version BIGINT PRIMARY KEY,
    name TEXT NOT NULL,
    checksum BYTEA NOT NULL,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
)`

type migration struct {
	version  int64
	name     string
	sql      string
	checksum []byte
}

func readMigrations(files fs.FS) ([]migration, error) {
	names, err := fs.Glob(files, "*.sql")
	if err != nil {
		return nil, err
	}
	var migrations []migration
	for _, name := range names {
		version, rest, found := strings.Cut(strings.TrimSuffix(name, ".sql"), "_")
		number, parseErr := strconv.ParseInt(version, 10, 64)
		if !found || parseErr != nil {
			return nil, fmt.Errorf("migration %s: want a name like 0001_name.sql", name)
		}
		content, err := fs.ReadFile(files, name)
		if err != nil {
			return nil, fmt.Errorf("migration %s: %w", name, err)
		}
		sum := sha512.Sum384(content)
		migrations = append(migrations, migration{
			version:  number,
			name:     strings.ReplaceAll(rest, "_", " "),
			sql:      string(content),
			checksum: sum[:],
		})
	}
	slices.SortFunc(migrations, func(a, b migration) int { return cmp.Compare(a.version, b.version) })
	for i := 1; i < len(migrations); i++ {
		if migrations[i].version == migrations[i-1].version {
			return nil, fmt.Errorf("two migrations have version %d", migrations[i].version)
		}
	}
	return migrations, nil
}

func migrate(ctx context.Context, conn *pgx.Conn, files fs.FS) error {
	migrations, err := readMigrations(files)
	if err != nil {
		return err
	}
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", migrateLock); err != nil {
		return fmt.Errorf("migrations: %w", err)
	}
	defer func() {
		_, _ = conn.Exec(context.Background(), "SELECT pg_advisory_unlock($1)", migrateLock)
	}()
	if _, err := conn.Exec(ctx, createMigrationsTable); err != nil {
		return fmt.Errorf("migrations: %w", err)
	}

	applied, err := appliedMigrations(ctx, conn)
	if err != nil {
		return err
	}
	known := map[int64]bool{}
	for _, m := range migrations {
		known[m.version] = true
	}
	for version := range applied {
		if !known[version] {
			return fmt.Errorf("migration %d was applied but its file is gone", version)
		}
	}
	for _, m := range migrations {
		if checksum, done := applied[m.version]; done {
			if !bytes.Equal(checksum, m.checksum) {
				return fmt.Errorf("migration %d was applied but its file has changed", m.version)
			}
			continue
		}
		if err := applyMigration(ctx, conn, m); err != nil {
			return err
		}
	}
	return nil
}

func appliedMigrations(ctx context.Context, conn *pgx.Conn) (map[int64][]byte, error) {
	rows, err := conn.Query(ctx, "SELECT version, checksum FROM schema_migrations")
	if err != nil {
		return nil, fmt.Errorf("migrations: %w", err)
	}
	applied := map[int64][]byte{}
	var version int64
	var checksum []byte
	_, err = pgx.ForEachRow(rows, []any{&version, &checksum}, func() error {
		applied[version] = checksum
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("migrations: %w", err)
	}
	return applied, nil
}

func applyMigration(ctx context.Context, conn *pgx.Conn, m migration) error {
	err := pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, m.sql); err != nil {
			return err
		}
		_, err := tx.Exec(ctx,
			"INSERT INTO schema_migrations (version, name, checksum) VALUES ($1, $2, $3)",
			m.version, m.name, m.checksum)
		return err
	})
	if err != nil {
		return fmt.Errorf("migration %d: %w", m.version, err)
	}
	return nil
}
