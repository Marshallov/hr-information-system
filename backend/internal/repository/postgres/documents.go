package postgres

import (
	"context"

	"hr-information-system/internal/domain"
)

func (s *Store) Document(c context.Context, id int64, kind string) (v domain.Document, err error) {
	err = s.QueryRow(c, "SELECT number,series,issued_by,issued_on::text FROM documents WHERE employee_id=$1 AND kind=$2", id, kind).Scan(&v.Number, &v.Series, &v.IssuedBy, &v.IssuedOn)
	return v, classify(err)
}

func (s *Store) SaveDocument(c context.Context, id int64, kind string, v domain.Document) error {
	_, err := s.Exec(c, `INSERT INTO documents(employee_id,kind,number,series,issued_by,issued_on) VALUES($1,$2,$3,$4,$5,$6::text::date)
 ON CONFLICT(employee_id,kind) DO UPDATE SET number=excluded.number,series=excluded.series,issued_by=excluded.issued_by,issued_on=excluded.issued_on`, id, kind, v.Number, v.Series, v.IssuedBy, v.IssuedOn)
	return classify(err)
}

func (s *Store) DeleteDocument(c context.Context, id int64, kind string) error {
	return changed(s.Exec(c, "DELETE FROM documents WHERE employee_id=$1 AND kind=$2", id, kind))
}
