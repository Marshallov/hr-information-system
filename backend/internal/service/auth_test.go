package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"golang.org/x/crypto/bcrypt"

	"hr-information-system/internal/domain"
)

func TestCredentials(t *testing.T) {
	ctx := t.Context()
	repo := NewMockIdentityRepository(gomock.NewController(t))
	s := NewAuth(repo, nil)
	password := "long password"
	email := "a@b.test"
	hashOf := func(secret string) gomock.Matcher {
		return gomock.Cond(func(h string) bool { return bcrypt.CompareHashAndPassword([]byte(h), []byte(secret)) == nil })
	}
	require.NoError(t, s.Bootstrap(ctx, "", "", "admin"))
	repo.EXPECT().Bootstrap(ctx, email, hashOf(password), "admin")
	require.NoError(t, s.Bootstrap(ctx, " A@B.TEST ", password, "admin"))
	invite := strings.Repeat("1", 64)
	repo.EXPECT().Register(ctx, digest(invite), hashOf(password))
	require.NoError(t, s.Register(ctx, invite, password))
	require.ErrorIs(t, s.Register(ctx, "short", password), domain.InvalidInvitation)
	require.ErrorIs(t, s.Register(ctx, invite, "short"), domain.Invalid)
	oldHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	require.NoError(t, err)
	account := domain.Account{User: domain.User{ID: 3}, PasswordHash: string(oldHash)}
	repo.EXPECT().AccountByID(ctx, account.ID).Return(account, nil).Times(2)
	require.ErrorIs(t, s.ChangePassword(ctx, account.ID, "wrong", "replacement"), domain.Unauthorized)
	repo.EXPECT().Password(ctx, account.ID, string(oldHash), hashOf("replacement"))
	require.NoError(t, s.ChangePassword(ctx, account.ID, password, "replacement"))
}

func TestSessionLifecycle(t *testing.T) {
	ctx := t.Context()
	ctrl := gomock.NewController(t)
	repo := NewMockIdentityRepository(ctrl)
	sessions := NewMockSessionRepository(ctrl)
	s := NewAuth(repo, sessions)
	hash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.MinCost)
	require.NoError(t, err)
	account := domain.Account{User: domain.User{ID: 7, Status: domain.UserStatusActive}, PasswordHash: string(hash), Version: 3}
	repo.EXPECT().AccountByEmail(ctx, "a@b.test").Return(account, nil).Times(2)
	denied, cookie, err := s.Login(ctx, "a@b.test", "wrong")
	require.Zero(t, denied)
	require.Empty(t, cookie)
	require.ErrorIs(t, err, domain.Unauthorized)
	var stored string
	sessions.EXPECT().Save(ctx, gomock.Any(), account.ID, account.Version).Do(func(_ context.Context, key string, _, _ int64) { stored = key })
	user, token, err := s.Login(ctx, " A@B.TEST ", "password")
	require.NoError(t, err)
	require.Equal(t, account.User, user)
	require.Len(t, token, 64)
	require.Equal(t, digest(token), stored)
	sessions.EXPECT().Lookup(ctx, stored).Return(account.ID, account.Version, nil).Times(2)
	repo.EXPECT().AccountByID(ctx, account.ID).Return(account, nil)
	user, err = s.Current(ctx, token)
	require.NoError(t, err)
	require.Equal(t, account.User, user)
	account.Version++
	repo.EXPECT().AccountByID(ctx, account.ID).Return(account, nil)
	_, err = s.Current(ctx, token)
	require.ErrorIs(t, err, domain.Unauthorized)
	sessions.EXPECT().Remove(ctx, stored)
	require.NoError(t, s.Logout(ctx, token))
}

func TestAdministration(t *testing.T) {
	ctx := t.Context()
	repo := NewMockAdminRepository(gomock.NewController(t))
	s := NewAdmin(repo)
	admin := domain.User{Role: domain.RoleAdmin}
	id := int64(3)
	var stored string
	repo.EXPECT().Invite(ctx, id, "a@b.test", gomock.Any()).DoAndReturn(func(_ context.Context, _ int64, _, key string) (int64, error) { stored = key; return 8, nil })
	key, token, err := s.Invite(ctx, admin, id, " A@B.TEST ")
	require.NoError(t, err)
	require.Equal(t, int64(8), key)
	require.Equal(t, digest(token), stored)
	repo.EXPECT().Accounts(ctx, "a", "hr", "active", 5, 10).Return([]domain.User{admin}, 12, nil)
	users, total, err := s.Accounts(ctx, admin, "a", "hr", "active", 5, 10)
	require.NoError(t, err)
	require.Equal(t, 12, total)
	require.Equal(t, []domain.User{admin}, users)
	require.ErrorIs(t, s.ChangeRole(ctx, admin, id, "invalid"), domain.Invalid)
	repo.EXPECT().ChangeAccess(ctx, id, "hr", "")
	require.NoError(t, s.ChangeRole(ctx, admin, id, domain.RoleHR))
	repo.EXPECT().ChangeAccess(ctx, id, "", "blocked")
	require.NoError(t, s.ChangeStatus(ctx, admin, id, domain.UserStatusBlocked))
	invites := []domain.Invitation{{ID: 8}}
	repo.EXPECT().Invitations(ctx).Return(invites, nil)
	got, err := s.Invitations(ctx, admin)
	require.NoError(t, err)
	require.Equal(t, invites, got)
	repo.EXPECT().RevokeInvite(ctx, key)
	require.NoError(t, s.RevokeInvite(ctx, admin, key))
	stats := domain.UserStatistics{Total: 9}
	repo.EXPECT().UserStats(ctx).Return(stats, nil)
	result, err := s.UserStats(ctx, admin)
	require.NoError(t, err)
	require.Equal(t, stats, result)
	_, err = s.UserStats(ctx, domain.User{Role: domain.RoleHR})
	require.ErrorIs(t, err, domain.Forbidden)
}

type probe func(context.Context) error

func (p probe) Ready(ctx context.Context) error { return p(ctx) }

func TestReadiness(t *testing.T) {
	offline := errors.New("offline")
	ok := probe(func(context.Context) error { return nil })
	failed := probe(func(context.Context) error { return offline })
	require.NoError(t, NewHealth(ok, ok).Ready(t.Context()))
	require.ErrorIs(t, NewHealth(failed, nil).Ready(t.Context()), offline)
	require.ErrorIs(t, NewHealth(ok, failed).Ready(t.Context()), offline)
}
