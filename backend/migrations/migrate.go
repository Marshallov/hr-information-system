// Package migrations applies the embedded PostgreSQL migrations in version order.
package migrations

import (
	"context"
	"crypto/sha256"
	"embed"
	"fmt"
	"io/fs"
	"strings"

	"github.com/jackc/pgx/v5"
)

//go:embed *.sql
var scripts embed.FS

type revision struct {
	Version  int
	Name     string
	Checksum string
}

type migration struct {
	revision
	sql string
}

func load() ([]migration, error) {
	names, err := fs.Glob(scripts, "*.sql")
	if err != nil {
		return nil, err
	}
	var list []migration
	for i, name := range names {
		version := i + 1
		if !strings.HasPrefix(name, fmt.Sprintf("%04d_", version)) {
			return nil, fmt.Errorf("ожидалась миграция %04d, получен файл %s", version, name)
		}
		data, err := scripts.ReadFile(name)
		if err != nil {
			return nil, err
		}
		// Windows and Unix checkouts must describe the same migration.
		sql := strings.ReplaceAll(string(data), "\r\n", "\n")
		list = append(list, migration{
			revision: revision{Version: version, Name: name, Checksum: fmt.Sprintf("%x", sha256.Sum256([]byte(sql)))},
			sql:      sql,
		})
	}
	return list, nil
}

const createHistory = `CREATE TABLE IF NOT EXISTS hris_schema_migrations (
    version integer PRIMARY KEY,
    name text NOT NULL,
    checksum text NOT NULL,
    applied_at timestamptz NOT NULL DEFAULT now()
)`

// Apply commits the pending SQL and its history together. Concurrent starts
// share the same transaction lock as the previous schema initializer.
func Apply(ctx context.Context, db interface {
	Begin(context.Context) (pgx.Tx, error)
}) error {
	list, err := load()
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(155460, 1)"); err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, createHistory); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, "SELECT version, name, checksum FROM hris_schema_migrations ORDER BY version")
		if err != nil {
			return err
		}
		applied, err := pgx.CollectRows(rows, pgx.RowToStructByPos[revision])
		if err != nil {
			return err
		}
		for i, m := range applied {
			if i >= len(list) || m != list[i].revision {
				return fmt.Errorf("история миграций расходится со сборкой на версии %d (%s)", m.Version, m.Name)
			}
		}
		for _, m := range list[len(applied):] {
			if _, err := tx.Exec(ctx, m.sql); err != nil {
				return fmt.Errorf("%s: %w", m.Name, err)
			}
			if _, err := tx.Exec(ctx, "INSERT INTO hris_schema_migrations (version, name, checksum) VALUES ($1, $2, $3)", m.Version, m.Name, m.Checksum); err != nil {
				return fmt.Errorf("запись версии %d: %w", m.Version, err)
			}
		}
		return nil
	})
}
