package main

import (
	"testing"

	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestRejectUnknownAction(t *testing.T) { require.Error(t, run([]string{"other"})) }

func TestCreateDemo(t *testing.T) {
	for _, tc := range []struct {
		name     string
		exists   bool
		password string
	}{
		{"already loaded", true, ""}, {"generate password", false, ""}, {"operator password", false, "long-secret"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("DEMO_PASSWORD", tc.password)
			db, err := pgxmock.NewConn()
			require.NoError(t, err)
			db.ExpectQuery("SELECT EXISTS").WillReturnRows(pgxmock.NewRows([]string{"exists"}).AddRow(tc.exists))
			if !tc.exists {
				db.ExpectExec("SELECT set_config").WithArgs(pgxmock.AnyArg(), pgxmock.AnyArg()).WillReturnResult(pgxmock.NewResult("SELECT", 1))
				db.ExpectExec("INSERT INTO departments").WillReturnResult(pgxmock.NewResult("INSERT", 1))
			}
			msg, err := create(t.Context(), db)
			require.NoError(t, err)
			require.NoError(t, db.ExpectationsWereMet())
			if tc.exists {
				require.Contains(t, msg, "уже загружен")
				return
			}
			require.Contains(t, msg, "invite@lab.example.test")
			if tc.password == "" {
				require.Contains(t, msg, "Пароль:")
			} else {
				require.NotContains(t, msg, tc.password)
			}
		})
	}
}

func TestResetDemoPasswords(t *testing.T) {
	t.Setenv("DEMO_PASSWORD", "long-secret")
	hash, err := hashPassword("long-secret")
	require.NoError(t, err)
	require.NoError(t, bcrypt.CompareHashAndPassword([]byte(hash), []byte("long-secret")))
	_, err = hashPassword("short")
	require.Error(t, err)
	for _, count := range []int64{4, 3} {
		db, err := pgxmock.NewConn()
		require.NoError(t, err)
		db.ExpectExec("UPDATE users SET password_hash=.*session_version=session_version\\+1 WHERE id IN").WithArgs(pgxmock.AnyArg()).WillReturnResult(pgxmock.NewResult("UPDATE", count))
		err = resetPassword(t.Context(), db)
		if count == 4 {
			require.NoError(t, err)
		} else {
			require.Error(t, err)
		}
		require.NoError(t, db.ExpectationsWereMet())
	}
}
