package service

import (
	"context"
	"strings"

	"hr-information-system/internal/domain"
)

func validKind(kind string) bool {
	return kind == "passport" || kind == "snils" || kind == "medical-policy"
}

func (s *Personnel) Document(ctx context.Context, actor domain.User, id int64, kind string) (domain.Document, error) {
	if !canReadCard(actor, id) {
		return domain.Document{}, domain.Forbidden
	}
	if !validKind(kind) {
		return domain.Document{}, domain.Missing
	}
	return s.records.Document(ctx, id, kind)
}

func (s *Personnel) SaveDocument(ctx context.Context, actor domain.User, id int64, kind string, doc domain.Document) error {
	if actor.Role != domain.RoleHR {
		return domain.Forbidden
	}
	if !validKind(kind) {
		return domain.Missing
	}
	if strings.TrimSpace(doc.Number) == "" {
		return domain.Explain(domain.Invalid, "Введите номер документа.")
	}
	if doc.IssuedOn != nil && !pastOrToday(*doc.IssuedOn) {
		return domain.Explain(domain.Invalid, "Дата выдачи должна быть корректной и не позднее сегодняшней даты.")
	}
	if kind == "passport" && (doc.Series == "" || doc.IssuedBy == "" || doc.IssuedOn == nil) {
		return domain.Explain(domain.Invalid, "Для паспорта укажите серию, кем и когда он выдан.")
	}
	return s.records.SaveDocument(ctx, id, kind, doc)
}

func (s *Personnel) DeleteDocument(ctx context.Context, actor domain.User, id int64, kind string) error {
	if actor.Role != domain.RoleHR {
		return domain.Forbidden
	}
	if !validKind(kind) {
		return domain.Missing
	}
	return s.records.DeleteDocument(ctx, id, kind)
}
