package service

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"hr-information-system/internal/domain"
)

// No repository calls are expected for a rejected operation.
func TestUnauthorizedOperations(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)
	hr := NewPersonnel(NewMockPersonnelRepository(ctrl))
	admin := NewAdmin(NewMockAdminRepository(ctrl))
	actor := domain.User{Role: domain.RoleEmployee, EmployeeID: 5}
	other := int64(8)
	cases := map[string]func() error{
		"create employee":        func() error { _, err := hr.CreateEmployee(ctx, actor, domain.Changes{}, nil); return err },
		"list employees":         func() error { _, _, err := hr.Employees(ctx, actor, domain.Filter{}); return err },
		"edit another card":      func() error { _, err := hr.UpdateEmployee(ctx, actor, other, domain.Changes{}); return err },
		"read another history":   func() error { _, err := hr.History(ctx, actor, other); return err },
		"assign":                 func() error { _, err := hr.Assign(ctx, actor, other, 0, domain.Assignment{}); return err },
		"terminate":              func() error { return hr.Terminate(ctx, actor, other, 1, "2024-01-01") },
		"headcount":              func() error { _, err := hr.Headcount(ctx, actor, ""); return err },
		"read another document":  func() error { _, err := hr.Document(ctx, actor, other, "snils"); return err },
		"delete document":        func() error { return hr.DeleteDocument(ctx, actor, actor.EmployeeID, "snils") },
		"save directory entry":   func() error { return hr.SaveEntry(ctx, actor, "grades", domain.DirectoryEntry{}, true) },
		"delete directory entry": func() error { return hr.DeleteEntry(ctx, actor, "grades", "A") },
		"invite":                 func() error { _, _, err := admin.Invite(ctx, actor, other, "a@b.test"); return err },
		"list accounts":          func() error { _, _, err := admin.Accounts(ctx, actor, "", "", "", 20, 0); return err },
		"change role":            func() error { return admin.ChangeRole(ctx, actor, other, domain.RoleAdmin) },
		"change status":          func() error { return admin.ChangeStatus(ctx, actor, other, domain.UserStatusBlocked) },
		"list invitations":       func() error { _, err := admin.Invitations(ctx, actor); return err },
		"revoke invitation":      func() error { return admin.RevokeInvite(ctx, actor, other) },
	}
	for name, operation := range cases {
		t.Run(name, func(t *testing.T) { require.ErrorIs(t, operation(), domain.Forbidden) })
	}
}
