package postgres

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/require"

	"hr-information-system/internal/domain"
)

func mockStore(t *testing.T) (*Store, pgxmock.PgxPoolIface) {
	t.Helper()
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.ExpectationsWereMet()) })
	return &Store{db}, db
}

func one(column string, value any) *pgxmock.Rows {
	return pgxmock.NewRows([]string{column}).AddRow(value)
}

func employeeRows() *pgxmock.Rows {
	return pgxmock.NewRows([]string{"id", "last_name", "first_name", "middle_name", "sex", "birth_date", "phone", "about", "current"}).AddRow(int64(42), "Test", "Anna", "", "", nil, "", "", nil)
}

func accountRows(role domain.Role) *pgxmock.Rows {
	return pgxmock.NewRows([]string{"id", "employee_id", "email", "password_hash", "role", "status", "session_version"}).AddRow(int64(7), int64(42), "a@b.test", "hash", role, domain.UserStatusActive, int64(5))
}

func TestEmployeeQueries(t *testing.T) {
	s, db := mockStore(t)
	ctx := t.Context()
	id := int64(42)
	db.ExpectQuery("FROM employees e .*WHERE e.id=").WithArgs(id).WillReturnRows(employeeRows())
	card, err := s.Employee(ctx, id)
	require.NoError(t, err)
	require.Equal(t, "Anna", card.FirstName)
	require.Equal(t, id, card.ID)
	filter := domain.Filter{Sort: "last_name", Order: "desc", Query: "Test", Limit: 2, Offset: 4}
	db.ExpectQuery("SELECT count").WithArgs("Test", "", "", "", "").WillReturnRows(one("count", 7))
	db.ExpectQuery("ORDER BY e.last_name desc,e.id LIMIT").WithArgs("Test", "", "", "", "", 2, 4).WillReturnRows(employeeRows())
	cards, total, err := s.Employees(ctx, filter)
	require.NoError(t, err)
	require.Equal(t, 7, total)
	require.Equal(t, []domain.Card{card}, cards)
	filter.Sort = "nonexistent"
	_, _, err = s.Employees(ctx, filter)
	require.ErrorIs(t, err, domain.Invalid)
	change := domain.Changes{Phone: new(string)}
	db.ExpectExec("UPDATE employees SET").WithArgs(id, change.FirstName, change.LastName, change.MiddleName, change.Sex, change.BirthDate, change.Phone, change.About).WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	require.NoError(t, s.UpdateEmployee(ctx, id, change))
	for _, constraint := range []string{"assignments_employee_id_fkey", "users_employee_id_fkey", "invitations_employee_id_fkey"} {
		db.ExpectExec("DELETE FROM employees").WithArgs(id).WillReturnError(&pgconn.PgError{Code: "23503", ConstraintName: constraint})
		err := s.DeleteEmployee(ctx, id)
		require.ErrorIs(t, err, domain.Conflict)
		require.NotEqual(t, domain.Conflict.Error(), err.Error())
	}
	db.ExpectExec("DELETE FROM employees").WithArgs(id).WillReturnResult(pgxmock.NewResult("DELETE", 0))
	require.ErrorIs(t, s.DeleteEmployee(ctx, id), domain.Missing)
}

// pgx.BeginFunc defers a final Rollback, which returns ErrTxClosed after completion.
func TestCreateWithAssignment(t *testing.T) {
	for _, rollback := range []bool{false, true} {
		s, db := mockStore(t)
		ctx := t.Context()
		id := int64(42)
		name := "Anna"
		changes := domain.Changes{FirstName: &name, LastName: &name}
		a := domain.Assignment{Department: "IT", Position: "Dev", Grade: "Sr", Start: "2020-01-01", Salary: "123.45"}
		db.ExpectBegin()
		db.ExpectQuery("INSERT INTO employees").WithArgs(&name, &name, changes.MiddleName, changes.Sex, changes.BirthDate, changes.Phone, changes.About).WillReturnRows(one("id", id))
		insert := db.ExpectQuery("INSERT INTO assignments").WithArgs(id, a.Department, a.Position, a.Grade, a.Salary, a.Start)
		if rollback {
			insert.WillReturnError(&pgconn.PgError{Code: "23503"})
			db.ExpectRollback()
		} else {
			insert.WillReturnRows(one("id", int64(9)))
			db.ExpectCommit()
		}
		db.ExpectRollback().WillReturnError(pgx.ErrTxClosed)
		got, err := s.CreateEmployee(ctx, changes, &a)
		if rollback {
			require.ErrorIs(t, err, domain.Conflict)
		} else {
			require.NoError(t, err)
			require.Equal(t, id, got)
		}
	}
}

func TestAssignmentTransactions(t *testing.T) {
	ctx := t.Context()
	id, previous := int64(42), int64(1)
	a := domain.Assignment{Department: "IT", Position: "Dev", Grade: "Sr", Start: "2020-01-01", Salary: "123.45"}
	for _, tc := range []struct {
		name    string
		closed  int64
		overlap bool
		want    error
	}{
		{"transfer", 1, false, nil}, {"stale assignment", 0, false, domain.Conflict}, {"overlapping dates", 1, true, domain.Conflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, db := mockStore(t)
			db.ExpectBegin()
			db.ExpectQuery("FROM employees WHERE id=.*FOR UPDATE").WithArgs(id).WillReturnRows(one("id", id))
			db.ExpectExec("UPDATE assignments SET end_date=").WithArgs(id, previous, a.Start).WillReturnResult(pgxmock.NewResult("UPDATE", tc.closed))
			if tc.closed == 1 {
				db.ExpectQuery("SELECT EXISTS").WithArgs(id, a.Start).WillReturnRows(one("exists", tc.overlap))
			}
			if tc.want == nil {
				db.ExpectQuery("INSERT INTO assignments").WithArgs(id, a.Department, a.Position, a.Grade, a.Salary, a.Start).WillReturnRows(one("id", int64(8)))
				db.ExpectCommit()
			} else {
				db.ExpectRollback()
			}
			db.ExpectRollback().WillReturnError(pgx.ErrTxClosed)
			got, err := s.Assign(ctx, id, previous, a)
			require.ErrorIs(t, err, tc.want)
			if err == nil {
				require.Equal(t, int64(8), got)
			}
		})
	}
	s, db := mockStore(t)
	db.ExpectBegin()
	db.ExpectQuery("FOR UPDATE").WithArgs(id).WillReturnRows(one("id", id))
	db.ExpectExec("UPDATE assignments SET end_date=.*date\\+1").WithArgs(id, previous, a.Start).WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	db.ExpectCommit()
	db.ExpectRollback().WillReturnError(pgx.ErrTxClosed)
	require.NoError(t, s.Terminate(ctx, id, previous, a.Start))
	db.ExpectQuery("FROM employees e").WithArgs(id).WillReturnRows(employeeRows())
	db.ExpectQuery("FROM assignments WHERE employee_id=.*ORDER BY start_date DESC").WithArgs(id).WillReturnRows(pgxmock.NewRows([]string{"id", "employee_id", "department", "position", "grade", "salary", "start", "end"}).AddRow(previous, id, "IT", "Dev", "Sr", "123.45", "2020-01-01", nil))
	history, err := s.History(ctx, id)
	require.NoError(t, err)
	require.Len(t, history, 1)
	require.Equal(t, previous, history[0].ID)
}

func TestDirectoriesAndDocuments(t *testing.T) {
	s, db := mockStore(t)
	ctx := t.Context()
	id := int64(42)
	e := domain.DirectoryEntry{Code: "IT", Name: "Development"}
	db.ExpectExec("INSERT INTO departments").WithArgs(e.Code, e.Name).WillReturnResult(pgxmock.NewResult("INSERT", 1))
	require.NoError(t, s.SaveEntry(ctx, "departments", e, true))
	db.ExpectExec("UPDATE departments SET name=").WithArgs(e.Code, e.Name).WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	require.NoError(t, s.SaveEntry(ctx, "departments", e, false))
	db.ExpectQuery("SELECT code,name FROM departments ORDER BY name,code").WillReturnRows(pgxmock.NewRows([]string{"code", "name"}).AddRow(e.Code, e.Name))
	entries, err := s.Directory(ctx, "departments")
	require.NoError(t, err)
	require.Equal(t, []domain.DirectoryEntry{e}, entries)
	db.ExpectExec("DELETE FROM departments").WithArgs(e.Code).WillReturnResult(pgxmock.NewResult("DELETE", 1))
	require.NoError(t, s.DeleteEntry(ctx, "departments", e.Code))
	_, err = s.Directory(ctx, "unknown")
	require.ErrorIs(t, err, domain.Missing)
	doc := domain.Document{Number: "123"}
	db.ExpectExec("INSERT INTO documents.*ON CONFLICT").WithArgs(id, "snils", "123", "", "", doc.IssuedOn).WillReturnResult(pgxmock.NewResult("INSERT", 1))
	require.NoError(t, s.SaveDocument(ctx, id, "snils", doc))
	db.ExpectQuery("FROM documents WHERE employee_id=").WithArgs(id, "snils").WillReturnRows(pgxmock.NewRows([]string{"number", "series", "issued_by", "issued_on"}).AddRow("123", "", "", nil))
	got, err := s.Document(ctx, id, "snils")
	require.NoError(t, err)
	require.Equal(t, doc, got)
	db.ExpectExec("DELETE FROM documents").WithArgs(id, "snils").WillReturnResult(pgxmock.NewResult("DELETE", 0))
	require.ErrorIs(t, s.DeleteDocument(ctx, id, "snils"), domain.Missing)
}

func TestAccountsAndInvitations(t *testing.T) {
	s, db := mockStore(t)
	ctx := t.Context()
	id := int64(7)
	email := "a@b.test"
	db.ExpectExec("INSERT INTO users.*ON CONFLICT").WithArgs(email, "hash", "hr").WillReturnResult(pgxmock.NewResult("INSERT", 1))
	require.NoError(t, s.Bootstrap(ctx, email, "hash", "hr"))
	db.ExpectQuery("FROM users WHERE email=").WithArgs(email).WillReturnRows(accountRows(domain.RoleHR))
	a, err := s.AccountByEmail(ctx, email)
	require.NoError(t, err)
	require.Equal(t, id, a.ID)
	require.Equal(t, "hash", a.PasswordHash)
	db.ExpectQuery("FROM users WHERE id=").WithArgs(id).WillReturnRows(accountRows(domain.RoleHR))
	byID, err := s.AccountByID(ctx, id)
	require.NoError(t, err)
	require.Equal(t, a, byID)
	rows := pgxmock.NewRows([]string{"id", "employee_id", "email", "role", "status"}).AddRow(a.ID, a.EmployeeID, a.Email, a.Role, a.Status)
	db.ExpectQuery(`SELECT id,coalesce\(employee_id,0\),email,role,status FROM users`).WithArgs("a", "hr", "active", 5, 0).WillReturnRows(rows)
	db.ExpectQuery("SELECT count").WithArgs("a", "hr", "active").WillReturnRows(one("count", 1))
	users, total, err := s.Accounts(ctx, "a", "hr", "active", 5, 0)
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Equal(t, []domain.User{a.User}, users)
	db.ExpectExec("UPDATE users SET password_hash=.*session_version=session_version\\+1").WithArgs(id, "hash", "new").WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	require.NoError(t, s.Password(ctx, id, "hash", "new"))
	db.ExpectQuery("INSERT INTO invitations.*ON CONFLICT").WithArgs(id, email, "digest").WillReturnRows(one("id", int64(9)))
	key, err := s.Invite(ctx, id, email, "digest")
	require.NoError(t, err)
	require.Equal(t, int64(9), key)
	db.ExpectQuery("FROM invitations ORDER BY id DESC").WillReturnRows(pgxmock.NewRows([]string{"id", "employee_id", "email", "expires_at"}).AddRow(key, id, email, "tomorrow"))
	invites, err := s.Invitations(ctx)
	require.NoError(t, err)
	require.Len(t, invites, 1)
	require.Equal(t, email, invites[0].Email)
	db.ExpectExec("DELETE FROM invitations WHERE id=").WithArgs(key).WillReturnResult(pgxmock.NewResult("DELETE", 1))
	require.NoError(t, s.RevokeInvite(ctx, key))
	for _, n := range []int64{1, 0} {
		db.ExpectExec("WITH claim AS .*DELETE FROM invitations.*expires_at>now.*INSERT INTO users").WithArgs("digest", "hash").WillReturnResult(pgxmock.NewResult("INSERT", n))
		err := s.Register(ctx, "digest", "hash")
		if n == 0 {
			require.ErrorIs(t, err, domain.InvalidInvitation)
		} else {
			require.NoError(t, err)
		}
	}
}

func TestLastAdministrator(t *testing.T) {
	for _, others := range []bool{false, true} {
		s, db := mockStore(t)
		id := int64(7)
		db.ExpectBegin()
		db.ExpectExec("LOCK TABLE users").WillReturnResult(pgxmock.NewResult("LOCK", 0))
		db.ExpectQuery("FROM users WHERE id=").WithArgs(id).WillReturnRows(accountRows(domain.RoleAdmin))
		db.ExpectQuery("SELECT EXISTS.*role='admin' AND status='active'").WithArgs(id).WillReturnRows(one("exists", others))
		if others {
			db.ExpectExec("UPDATE users SET role=.*session_version=session_version\\+1").WithArgs(id, "", "blocked").WillReturnResult(pgxmock.NewResult("UPDATE", 1))
			db.ExpectCommit()
		} else {
			db.ExpectRollback()
		}
		db.ExpectRollback().WillReturnError(pgx.ErrTxClosed)
		err := s.ChangeAccess(t.Context(), id, "", "blocked")
		if others {
			require.NoError(t, err)
		} else {
			require.ErrorIs(t, err, domain.Conflict)
		}
	}
}

func TestStatistics(t *testing.T) {
	s, db := mockStore(t)
	ctx := t.Context()
	db.ExpectQuery("SELECT department_code,count.*GROUP BY department_code").WithArgs("2024-01-01").WillReturnRows(pgxmock.NewRows([]string{"department_code", "count"}).AddRow("IT", 3))
	counts, err := s.Stats(ctx, "2024-01-01")
	require.NoError(t, err)
	require.Equal(t, []domain.Count{{Code: "IT", Count: 3}}, counts)
	db.ExpectQuery("SELECT count.*avg\\(registration_wait\\)").WillReturnRows(pgxmock.NewRows([]string{"total", "active", "blocked", "employee", "hr", "admin", "measured", "avg"}).AddRow(4, 3, 1, 2, 1, 1, 0, nil))
	stats, err := s.UserStats(ctx)
	require.NoError(t, err)
	require.Equal(t, domain.UserStatistics{Total: 4, Active: 3, Blocked: 1, Employee: 2, HR: 1, Admin: 1}, stats)
	db.ExpectPing()
	require.NoError(t, s.Ready(ctx))
}

func TestDatabaseErrors(t *testing.T) {
	_, err := Open(t.Context(), "://bad url")
	require.Error(t, err)
	for _, tc := range []struct{ err, want error }{{pgx.ErrNoRows, domain.Missing}, {&pgconn.PgError{Code: "23505"}, domain.Conflict}, {&pgconn.PgError{Code: "22007"}, domain.Invalid}} {
		require.ErrorIs(t, classify(tc.err), tc.want)
	}
	offline := errors.New("offline")
	require.ErrorIs(t, classify(offline), offline)
}

func TestTransferRollsBackWhenNewAssignmentFails(t *testing.T) {
	store, db := mockStore(t)
	id, previous := int64(42), int64(7)
	next := domain.Assignment{Start: "2024-03-01", Department: "IT", Position: "Dev", Grade: "Sr", Salary: "100.00"}
	db.ExpectBegin()
	db.ExpectQuery("FROM employees WHERE id=.*FOR UPDATE").WithArgs(id).WillReturnRows(one("id", id))
	db.ExpectExec("UPDATE assignments SET end_date=").WithArgs(id, previous, next.Start).WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	db.ExpectQuery("SELECT EXISTS").WithArgs(id, next.Start).WillReturnRows(one("exists", false))
	db.ExpectQuery("INSERT INTO assignments").WithArgs(id, next.Department, next.Position, next.Grade, next.Salary, next.Start).WillReturnError(&pgconn.PgError{Code: "23503"})
	db.ExpectRollback()
	db.ExpectRollback().WillReturnError(pgx.ErrTxClosed)

	_, err := store.Assign(t.Context(), id, previous, next)
	require.ErrorIs(t, err, domain.Conflict)
}

func TestTerminationRejectsStaleAssignment(t *testing.T) {
	store, db := mockStore(t)
	id, assignment := int64(42), int64(7)
	db.ExpectBegin()
	db.ExpectQuery("FROM employees WHERE id=.*FOR UPDATE").WithArgs(id).WillReturnRows(one("id", id))
	db.ExpectExec("UPDATE assignments SET end_date=").WithArgs(id, assignment, "2024-03-01").WillReturnResult(pgxmock.NewResult("UPDATE", 0))
	db.ExpectRollback()
	db.ExpectRollback().WillReturnError(pgx.ErrTxClosed)
	require.ErrorIs(t, store.Terminate(t.Context(), id, assignment, "2024-03-01"), domain.Conflict)
}
