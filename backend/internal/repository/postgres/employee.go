package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"hr-information-system/internal/domain"
)

const cardFields = `
 e.id, e.last_name, e.first_name, e.middle_name, e.sex, e.birth_date::text, e.phone, e.about,
 CASE WHEN a.id IS NULL THEN NULL ELSE jsonb_build_object(
     'id', a.id,
     'employeeId', a.employee_id,
     'departmentCode', a.department_code,
     'positionCode', a.position_code,
     'gradeCode', a.grade_code,
     'salary', a.salary::text,
     'startDate', a.start_date::text,
     'endDate', a.end_date::text
 ) END`

const cardFrom = `
 FROM employees e
 LEFT JOIN assignments a ON a.employee_id = e.id
     AND a.start_date <= current_date
     AND (a.end_date IS NULL OR a.end_date > current_date)
`

func card(row pgx.Row) (v domain.Card, err error) {
	err = row.Scan(&v.ID, &v.LastName, &v.FirstName, &v.MiddleName, &v.Sex, &v.BirthDate, &v.Phone, &v.About, &v.Current)
	return v, classify(err)
}

func (s *Store) Employee(c context.Context, id int64) (domain.Card, error) {
	return card(s.QueryRow(c, "SELECT "+cardFields+cardFrom+"WHERE e.id=$1", id))
}

func (s *Store) Employees(c context.Context, f domain.Filter) ([]domain.Card, int, error) {
	const filter = ` WHERE strpos(lower(concat_ws(' ',e.last_name,e.first_name,e.middle_name)),lower($1))>0
 AND ($2='' OR a.department_code=$2) AND ($3='' OR a.position_code=$3) AND ($4='' OR a.grade_code=$4)
 AND ($5='' OR $5=CASE WHEN a.id IS NOT NULL THEN 'active' WHEN EXISTS(SELECT 1 FROM assignments h WHERE h.employee_id=e.id) THEN 'former' ELSE 'unassigned' END)`
	sorts := map[string]string{
		"last_name":        "e.last_name",
		"department":       "a.department_code",
		"position":         "a.position_code",
		"assignment_start": "a.start_date",
		"id":               "e.id",
	}
	order, ok := sorts[f.Sort]
	if !ok || (f.Order != "asc" && f.Order != "desc") {
		return nil, 0, domain.Invalid
	}

	args := []any{f.Query, f.Department, f.Position, f.Grade, f.Status}
	var total int
	if err := s.QueryRow(c, "SELECT count(*)"+cardFrom+filter, args...).Scan(&total); err != nil {
		return nil, 0, classify(err)
	}

	rows, err := s.Query(c, "SELECT "+cardFields+cardFrom+filter+" ORDER BY "+order+" "+f.Order+",e.id LIMIT $6 OFFSET $7", append(args, f.Limit, f.Offset)...)
	if err != nil {
		return nil, 0, classify(err)
	}

	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (domain.Card, error) { return card(r) })
	return list, total, classify(err)
}

func (s *Store) CreateEmployee(c context.Context, v domain.Changes, first *domain.Assignment) (id int64, err error) {
	err = pgx.BeginFunc(c, s.Pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(c, `INSERT INTO employees(first_name,last_name,middle_name,sex,birth_date,phone,about)
 VALUES($1,$2,coalesce($3,''),coalesce($4,''),$5::text::date,coalesce($6,''),coalesce($7,'')) RETURNING id`, v.FirstName, v.LastName, v.MiddleName, v.Sex, v.BirthDate, v.Phone, v.About).Scan(&id)
		if err == nil && first != nil {
			_, err = insertAssignment(c, tx, id, *first)
		}
		return err
	})
	return id, classify(err)
}

func (s *Store) UpdateEmployee(c context.Context, id int64, v domain.Changes) error {
	const query = `
     UPDATE employees SET
         first_name  = coalesce($2, first_name),
         last_name   = coalesce($3, last_name),
         middle_name = coalesce($4, middle_name),
         sex         = coalesce($5, sex),
         birth_date  = coalesce($6::text::date, birth_date),
         phone       = coalesce($7, phone),
         about       = coalesce($8, about)
     WHERE id = $1`

	return changed(s.Exec(c, query, id, v.FirstName, v.LastName, v.MiddleName,
		v.Sex, v.BirthDate, v.Phone, v.About))
}

func (s *Store) DeleteEmployee(c context.Context, id int64) error {
	tag, err := s.Exec(c, "DELETE FROM employees WHERE id=$1", id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		switch pgErr.ConstraintName {
		case "assignments_employee_id_fkey":
			return domain.Explain(domain.Conflict, "Карточка содержит историю назначений. Для завершения работы сотрудника оформите увольнение.")
		case "users_employee_id_fkey":
			return domain.Explain(domain.Conflict, "С карточкой связана учётная запись. Чтобы закрыть доступ, попросите администратора заблокировать её.")
		case "invitations_employee_id_fkey":
			return domain.Explain(domain.Conflict, "Сначала попросите администратора отозвать приглашение для этой карточки.")
		}
	}
	return changed(tag, err)
}
