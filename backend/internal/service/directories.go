package service

import (
	"context"
	"strings"

	"hr-information-system/internal/domain"
)

func (s *Personnel) Directory(ctx context.Context, name string) ([]domain.DirectoryEntry, error) {
	return s.records.Directory(ctx, name)
}

func (s *Personnel) SaveEntry(ctx context.Context, actor domain.User, name string, v domain.DirectoryEntry, create bool) error {
	if actor.Role != domain.RoleHR {
		return domain.Forbidden
	}
	if strings.TrimSpace(v.Name) == "" || strings.TrimSpace(v.Code) == "" || strings.ContainsAny(v.Code, "/?#") {
		return domain.Invalid
	}
	return s.records.SaveEntry(ctx, name, v, create)
}

func (s *Personnel) DeleteEntry(ctx context.Context, actor domain.User, name, code string) error {
	if actor.Role != domain.RoleHR {
		return domain.Forbidden
	}
	return s.records.DeleteEntry(ctx, name, code)
}
