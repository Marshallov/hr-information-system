package service

import (
	"context"

	"hr-information-system/internal/domain"
)

type Admin struct{ accounts AdminRepository }

func NewAdmin(accounts AdminRepository) *Admin { return &Admin{accounts: accounts} }

func (a *Admin) Invite(ctx context.Context, actor domain.User, id int64, email string) (int64, string, error) {
	if actor.Role != domain.RoleAdmin {
		return 0, "", domain.Forbidden
	}
	email, err := emailAddress(email)
	if err != nil || id <= 0 {
		return 0, "", domain.Invalid
	}

	inviteToken, err := token()
	if err != nil {
		return 0, "", err
	}

	key, err := a.accounts.Invite(ctx, id, email, digest(inviteToken))
	if err != nil {
		return 0, "", err
	}
	return key, inviteToken, nil
}

func (s *Admin) Accounts(ctx context.Context, actor domain.User, q, role, status string, limit, offset int) ([]domain.User, int, error) {
	if actor.Role != domain.RoleAdmin {
		return nil, 0, domain.Forbidden
	}
	return s.accounts.Accounts(ctx, q, role, status, limit, offset)
}

func (s *Admin) ChangeRole(ctx context.Context, actor domain.User, id int64, role domain.Role) error {
	if actor.Role != domain.RoleAdmin {
		return domain.Forbidden
	}
	switch role {
	case domain.RoleEmployee, domain.RoleHR, domain.RoleAdmin:
	default:
		return domain.Invalid
	}
	return s.accounts.ChangeAccess(ctx, id, string(role), "")
}

func (s *Admin) ChangeStatus(ctx context.Context, actor domain.User, id int64, status domain.UserStatus) error {
	if actor.Role != domain.RoleAdmin {
		return domain.Forbidden
	}
	if status != domain.UserStatusActive && status != domain.UserStatusBlocked {
		return domain.Invalid
	}
	return s.accounts.ChangeAccess(ctx, id, "", string(status))
}

func (s *Admin) Invitations(ctx context.Context, actor domain.User) ([]domain.Invitation, error) {
	if actor.Role != domain.RoleAdmin {
		return nil, domain.Forbidden
	}
	return s.accounts.Invitations(ctx)
}

func (s *Admin) RevokeInvite(ctx context.Context, actor domain.User, id int64) error {
	if actor.Role != domain.RoleAdmin {
		return domain.Forbidden
	}
	return s.accounts.RevokeInvite(ctx, id)
}

func (s *Admin) UserStats(ctx context.Context, actor domain.User) (domain.UserStatistics, error) {
	if actor.Role != domain.RoleAdmin {
		return domain.UserStatistics{}, domain.Forbidden
	}
	return s.accounts.UserStats(ctx)
}
