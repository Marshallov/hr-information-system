package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"hr-information-system/internal/domain"
)

type Pool interface {
	Begin(context.Context) (pgx.Tx, error)
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
	Ping(context.Context) error
	Close()
}

type Store struct{ Pool }

func Open(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if err = pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{pool}, nil
}

func classify(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Missing
	}

	var p *pgconn.PgError
	if errors.As(err, &p) {
		switch p.Code {
		case "23503", "23505", "40001":
			return domain.Conflict
		case "23514", "22003", "22007", "22008", "22P02":
			return domain.Invalid
		}
	}
	return err
}

func changed(tag pgconn.CommandTag, err error) error {
	if err != nil {
		return classify(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.Missing
	}
	return nil
}

func (s *Store) Ready(ctx context.Context) error { return s.Ping(ctx) }
