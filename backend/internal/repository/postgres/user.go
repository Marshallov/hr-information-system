package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"hr-information-system/internal/domain"
)

const accountFields = "id,coalesce(employee_id,0),email,password_hash,role,status,session_version"

func scanAccount(row pgx.Row) (a domain.Account, err error) {
	err = row.Scan(&a.ID, &a.EmployeeID, &a.Email, &a.PasswordHash, &a.Role, &a.Status, &a.Version)
	return a, classify(err)
}

func (s *Store) AccountByEmail(c context.Context, email string) (domain.Account, error) {
	return scanAccount(s.QueryRow(c, "SELECT "+accountFields+" FROM users WHERE email=$1", email))
}

func (s *Store) AccountByID(c context.Context, id int64) (domain.Account, error) {
	return scanAccount(s.QueryRow(c, "SELECT "+accountFields+" FROM users WHERE id=$1", id))
}

func (s *Store) Bootstrap(c context.Context, email, hash, role string) error {
	_, err := s.Exec(c, "INSERT INTO users(email,password_hash,role) VALUES($1,$2,$3) ON CONFLICT(email) DO NOTHING", email, hash, role)
	return classify(err)
}

func (s *Store) Invite(c context.Context, id int64, email, digest string) (int64, error) {
	const query = `
		INSERT INTO invitations (employee_id, email, token_hash, expires_at)
		SELECT $1, $2, $3, now() + interval '24 hours'
		WHERE NOT EXISTS (SELECT 1 FROM users WHERE employee_id = $1 OR email = $2)
		ON CONFLICT (employee_id) DO UPDATE SET
			email = excluded.email,
			token_hash = excluded.token_hash,
			issued_at = excluded.issued_at,
			expires_at = excluded.expires_at
		RETURNING id`

	var key int64
	err := s.QueryRow(c, query, id, email, digest).Scan(&key)
	if errors.Is(err, pgx.ErrNoRows) {
		err = domain.Explain(domain.Conflict, "Для этой карточки или почты уже существует учётная запись.")
	}
	return key, classify(err)
}

// Погашение приглашения и создание аккаунта выполняются одним запросом.
func (s *Store) Register(c context.Context, digest, hash string) error {
	const query = `
		WITH claim AS (
			DELETE FROM invitations
			WHERE token_hash=$1 AND expires_at>now()
			RETURNING employee_id, email, issued_at
		)
		INSERT INTO users (employee_id, email, password_hash, role, registration_wait)
		SELECT employee_id, email, $2, 'employee', now() - issued_at FROM claim`

	tag, err := s.Exec(c, query, digest, hash)
	if err == nil && tag.RowsAffected() == 0 {
		return domain.InvalidInvitation
	}
	return classify(err)
}

func (s *Store) Invitations(c context.Context) ([]domain.Invitation, error) {
	rows, err := s.Query(c, "SELECT id,employee_id,email,expires_at::text FROM invitations ORDER BY id DESC")
	if err != nil {
		return nil, classify(err)
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Invitation])
}

func (s *Store) RevokeInvite(c context.Context, id int64) error {
	return changed(s.Exec(c, "DELETE FROM invitations WHERE id=$1", id))
}

func (s *Store) Accounts(c context.Context, q, role, status string, limit, offset int) ([]domain.User, int, error) {
	const filter = ` FROM users
		WHERE strpos(email,lower($1)) > 0
		  AND ($2 = '' OR role = $2)
		  AND ($3 = '' OR status = $3)`

	rows, err := s.Query(c, "SELECT "+accountFields+filter+" ORDER BY id LIMIT $4 OFFSET $5",
		q, role, status, limit, offset)
	if err != nil {
		return nil, 0, classify(err)
	}

	items, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (domain.User, error) {
		a, err := scanAccount(r)
		return a.User, classify(err)
	})
	if err != nil {
		return nil, 0, classify(err)
	}

	var total int
	err = s.QueryRow(c, "SELECT count(*)"+filter, q, role, status).Scan(&total)
	return items, total, classify(err)
}

func (s *Store) ChangeAccess(c context.Context, id int64, role, status string) error {
	err := pgx.BeginFunc(c, s.Pool, func(tx pgx.Tx) error {
		// Блокировка сериализует изменения доступа, чтобы два администратора
		// не могли одновременно лишить друг друга прав последнего администратора.
		if _, err := tx.Exec(c, "LOCK TABLE users IN SHARE ROW EXCLUSIVE MODE"); err != nil {
			return err
		}

		a, err := scanAccount(tx.QueryRow(c, "SELECT "+accountFields+" FROM users WHERE id=$1", id))
		if err != nil {
			return err
		}
		if a.Role == domain.RoleAdmin && a.IsActive() && ((role != "" && role != "admin") || status == "blocked") {
			var others bool
			if err = tx.QueryRow(c, "SELECT EXISTS(SELECT 1 FROM users WHERE id<>$1 AND role='admin' AND status='active')", id).Scan(&others); err != nil {
				return err
			}
			if !others {
				return domain.Explain(domain.Conflict, "В системе должен остаться хотя бы один активный администратор.")
			}
		}
		_, err = tx.Exec(c, "UPDATE users SET role=coalesce(nullif($2,''),role),status=coalesce(nullif($3,''),status),session_version=session_version+1 WHERE id=$1", id, role, status)
		return err
	})
	return classify(err)
}

func (s *Store) Password(c context.Context, id int64, oldHash, newHash string) error {
	return changed(s.Exec(c, "UPDATE users SET password_hash=$3,session_version=session_version+1 WHERE id=$1 AND password_hash=$2", id, oldHash, newHash))
}
