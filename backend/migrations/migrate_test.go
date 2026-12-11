package migrations

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/require"
)

func TestApply(t *testing.T) {
	list, err := load()
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(list), 2)
	failed := errors.New("DDL denied")
	for _, tc := range []struct {
		name                   string
		already                int
		changeHistory, failSQL bool
	}{
		{"new database", 0, false, false}, {"pending upgrade", 1, false, false},
		{"all applied", len(list), false, false}, {"changed file", 1, true, false}, {"failure rolls back batch", 0, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, err := pgxmock.NewPool(pgxmock.QueryMatcherOption(pgxmock.QueryMatcherEqual))
			require.NoError(t, err)
			db.ExpectBegin()
			db.ExpectExec("SELECT pg_advisory_xact_lock(155460, 1)").WillReturnResult(pgxmock.NewResult("SELECT", 1))
			db.ExpectExec(createHistory).WillReturnResult(pgxmock.NewResult("CREATE", 0))
			rows := pgxmock.NewRows([]string{"version", "name", "checksum"})
			for _, m := range list[:tc.already] {
				sum := m.Checksum
				if tc.changeHistory {
					sum = "changed"
				}
				rows.AddRow(m.Version, m.Name, sum)
			}
			db.ExpectQuery("SELECT version, name, checksum FROM hris_schema_migrations ORDER BY version").WillReturnRows(rows)
			if !tc.changeHistory {
				for _, m := range list[tc.already:] {
					ddl := db.ExpectExec(m.sql)
					if tc.failSQL && m.Version == 2 {
						ddl.WillReturnError(failed)
						break
					}
					ddl.WillReturnResult(pgxmock.NewResult("ALTER", 0))
					db.ExpectExec("INSERT INTO hris_schema_migrations (version, name, checksum) VALUES ($1, $2, $3)").WithArgs(m.Version, m.Name, m.Checksum).WillReturnResult(pgxmock.NewResult("INSERT", 1))
				}
			}
			if tc.changeHistory || tc.failSQL {
				db.ExpectRollback()
			} else {
				db.ExpectCommit()
			}
			db.ExpectRollback().WillReturnError(pgx.ErrTxClosed)
			err = Apply(t.Context(), db)
			switch {
			case tc.changeHistory:
				require.ErrorContains(t, err, "версии 1")
			case tc.failSQL:
				require.ErrorIs(t, err, failed)
			default:
				require.NoError(t, err)
			}
			require.NoError(t, db.ExpectationsWereMet())
		})
	}
}
