package schema

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/require"
)

func TestEnsure(t *testing.T) {
	failure := errors.New("DDL denied")
	for _, tc := range []struct {
		name       string
		current    bool
		upgradeErr error
	}{
		{"current", true, nil}, {"legacy", false, nil}, {"upgrade rolls back", false, failure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, err := pgxmock.NewPool()
			require.NoError(t, err)
			db.ExpectBegin()
			db.ExpectExec("SELECT pg_advisory_xact_lock").WillReturnResult(pgxmock.NewResult("SELECT", 1))
			db.ExpectExec("CREATE TABLE IF NOT EXISTS employees").WillReturnResult(pgxmock.NewResult("CREATE", 0))
			db.ExpectQuery("SELECT EXISTS.*registration_wait.*issued_at").WillReturnRows(pgxmock.NewRows([]string{"exists"}).AddRow(tc.current))
			if !tc.current {
				upgrade := db.ExpectExec("ALTER TABLE users ADD COLUMN IF NOT EXISTS registration_wait")
				if tc.upgradeErr != nil {
					upgrade.WillReturnError(tc.upgradeErr)
				} else {
					upgrade.WillReturnResult(pgxmock.NewResult("ALTER", 0))
				}
			}
			if tc.upgradeErr != nil {
				db.ExpectRollback()
			} else {
				db.ExpectCommit()
			}
			db.ExpectRollback().WillReturnError(pgx.ErrTxClosed)
			require.ErrorIs(t, Ensure(t.Context(), db), tc.upgradeErr)
			require.NoError(t, db.ExpectationsWereMet())
		})
	}
}
