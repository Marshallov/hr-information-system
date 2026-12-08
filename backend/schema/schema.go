// Package schema prepares the PostgreSQL objects used by the application.
package schema

import (
	"context"
	_ "embed"

	"github.com/jackc/pgx/v5"
)

//go:embed schema.sql
var tables string

//go:embed registration_stats.sql
var registrationStats string

func Ensure(ctx context.Context, db interface {
	Begin(context.Context) (pgx.Tx, error)
}) error {
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		// Concurrent starts must not race while creating the same relation.
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(155460, 1)"); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, tables); err != nil {
			return err
		}

		const hasStats = `
			SELECT EXISTS (SELECT FROM pg_attribute WHERE attrelid = 'users'::regclass
			               AND attname = 'registration_wait' AND NOT attisdropped)
			   AND EXISTS (SELECT FROM pg_attribute WHERE attrelid = 'invitations'::regclass
			               AND attname = 'issued_at' AND attnotnull AND atthasdef AND NOT attisdropped)`
		var current bool
		if err := tx.QueryRow(ctx, hasStats).Scan(&current); err != nil {
			return err
		}
		if !current {
			_, err := tx.Exec(ctx, registrationStats)
			return err
		}
		return nil
	})
}
