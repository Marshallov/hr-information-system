package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"hr-information-system/internal/domain"
)

const assignmentFields = "id,employee_id,department_code,position_code,grade_code,salary::text,start_date::text,end_date::text"

func insertAssignment(c context.Context, tx pgx.Tx, id int64, v domain.Assignment) (int64, error) {
	const query = `
		INSERT INTO assignments (employee_id, department_code, position_code, grade_code, salary, start_date)
		VALUES ($1, $2, $3, $4, $5::text::numeric, $6::text::date)
		RETURNING id`

	var key int64
	err := tx.QueryRow(c, query, id, v.Department, v.Position, v.Grade, v.Salary, v.Start).Scan(&key)
	return key, classify(err)
}

func (s *Store) History(c context.Context, id int64) ([]domain.Assignment, error) {
	if _, err := s.Employee(c, id); err != nil {
		return nil, classify(err)
	}

	rows, err := s.Query(c, "SELECT "+assignmentFields+" FROM assignments WHERE employee_id=$1 ORDER BY start_date DESC", id)
	if err != nil {
		return nil, classify(err)
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Assignment])
}

// Приём, перевод и увольнение блокируют одну и ту же карточку до конца транзакции.
func (s *Store) Assign(c context.Context, id, previous int64, v domain.Assignment) (key int64, err error) {
	err = pgx.BeginFunc(c, s.Pool, func(tx pgx.Tx) error {
		var locked int64
		if err := tx.QueryRow(c, "SELECT id FROM employees WHERE id=$1 FOR UPDATE", id).Scan(&locked); err != nil {
			return err
		}
		if previous != 0 {
			tag, err := tx.Exec(c, `UPDATE assignments SET end_date=$3::text::date
				WHERE employee_id=$1 AND id=$2
				  AND end_date IS NULL AND start_date<$3::text::date`, id, previous, v.Start)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != 1 {
				return domain.Explain(domain.Conflict, "Обновите карточку и выберите текущее назначение. Дата перевода должна быть позже даты его начала.")
			}
		}

		var overlaps bool
		if err := tx.QueryRow(c, `SELECT EXISTS (
			SELECT 1 FROM assignments
			WHERE employee_id=$1 AND (end_date IS NULL OR end_date>$2::text::date)
		)`, id, v.Start).Scan(&overlaps); err != nil {
			return err
		}
		if overlaps {
			return domain.Explain(domain.Conflict, "На выбранную дату уже есть назначение или период пересекается с кадровой историей. Проверьте даты в карточке.")
		}

		var err error
		key, err = insertAssignment(c, tx, id, v)
		return err
	})
	return key, classify(err)
}

func (s *Store) Terminate(c context.Context, id, assignment int64, last string) error {
	err := pgx.BeginFunc(c, s.Pool, func(tx pgx.Tx) error {
		var locked int64
		if err := tx.QueryRow(c, "SELECT id FROM employees WHERE id=$1 FOR UPDATE", id).Scan(&locked); err != nil {
			return err
		}

		tag, err := tx.Exec(c, `UPDATE assignments SET end_date=$3::text::date+1
			WHERE employee_id=$1 AND id=$2
			  AND end_date IS NULL AND start_date<=$3::text::date`, id, assignment, last)
		if err == nil && tag.RowsAffected() == 0 {
			return domain.Explain(domain.Conflict, "Обновите карточку и проверьте последний рабочий день. Он должен быть не раньше начала действующего назначения.")
		}
		return err
	})
	return classify(err)
}
