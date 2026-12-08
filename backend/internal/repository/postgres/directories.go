package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"hr-information-system/internal/domain"
)

func directory(name string) (string, error) {
	switch name {
	case "departments", "positions", "grades":
		return name, nil
	}
	return "", domain.Missing
}

func (s *Store) Directory(c context.Context, name string) ([]domain.DirectoryEntry, error) {
	table, err := directory(name)
	if err != nil {
		return nil, classify(err)
	}

	rows, err := s.Query(c, "SELECT code,name FROM "+table+" ORDER BY name,code")
	if err != nil {
		return nil, classify(err)
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[domain.DirectoryEntry])
}

func (s *Store) SaveEntry(c context.Context, name string, v domain.DirectoryEntry, create bool) error {
	table, err := directory(name)
	if err != nil {
		return classify(err)
	}
	if create {
		_, err = s.Exec(c, "INSERT INTO "+table+"(code,name) VALUES($1,$2)", v.Code, v.Name)
		return classify(err)
	}
	return changed(s.Exec(c, "UPDATE "+table+" SET name=$2 WHERE code=$1", v.Code, v.Name))
}

func (s *Store) DeleteEntry(c context.Context, name, code string) error {
	table, err := directory(name)
	if err != nil {
		return classify(err)
	}
	return changed(s.Exec(c, "DELETE FROM "+table+" WHERE code=$1", code))
}
