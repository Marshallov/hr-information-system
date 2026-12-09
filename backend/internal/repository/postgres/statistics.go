package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"hr-information-system/internal/domain"
)

func (s *Store) Stats(c context.Context, date string) ([]domain.Count, error) {
	const query = `
		SELECT department_code,count(*)
		FROM assignments
		WHERE start_date <= $1::text::date
		  AND (end_date IS NULL OR end_date > $1::text::date)
		GROUP BY department_code
		ORDER BY department_code`

	rows, err := s.Query(c, query, date)
	if err != nil {
		return nil, classify(err)
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Count])
}

func (s *Store) UserStats(c context.Context) (domain.UserStatistics, error) {
	const query = `
		SELECT count(*),
		       count(*) FILTER (WHERE status = 'active'),
		       count(*) FILTER (WHERE status = 'blocked'),
		       count(*) FILTER (WHERE role = 'employee'),
		       count(*) FILTER (WHERE role = 'hr'),
		       count(*) FILTER (WHERE role = 'admin'),
		       count(registration_wait),
		       extract(epoch FROM avg(registration_wait))::double precision
		FROM users`

	var stats domain.UserStatistics
	err := s.QueryRow(c, query).Scan(
		&stats.Total, &stats.Active, &stats.Blocked,
		&stats.Employee, &stats.HR, &stats.Admin,
		&stats.MeasuredRegistrations, &stats.AverageRegistrationWaitSeconds,
	)
	return stats, classify(err)
}
