package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"golang.org/x/crypto/bcrypt"

	"hr-information-system/internal/domain"
)

func TestAuthFailurePaths(t *testing.T) {
	ctx := t.Context()
	repo := NewMockIdentityRepository(gomock.NewController(t))
	sessions := NewMockSessionRepository(gomock.NewController(t))
	auth := NewAuth(repo, sessions)
	offline := errors.New("repository unavailable")

	require.ErrorIs(t, auth.Bootstrap(ctx, "not-an-email", "long password", "admin"), domain.Invalid)
	require.ErrorIs(t, auth.Bootstrap(ctx, "a@b.test", "short", "admin"), domain.Invalid)
	repo.EXPECT().Bootstrap(ctx, "a@b.test", gomock.Any(), "admin").Return(offline)
	require.ErrorIs(t, auth.Bootstrap(ctx, "a@b.test", "long password", "admin"), offline)

	_, _, err := auth.Login(ctx, "not-an-email", "long password")
	require.ErrorIs(t, err, domain.Unauthorized)
	repo.EXPECT().AccountByEmail(ctx, "missing@b.test").Return(domain.Account{}, domain.Missing)
	_, _, err = auth.Login(ctx, "missing@b.test", "long password")
	require.ErrorIs(t, err, domain.Unauthorized)
	repo.EXPECT().AccountByEmail(ctx, "error@b.test").Return(domain.Account{}, offline)
	_, _, err = auth.Login(ctx, "error@b.test", "long password")
	require.ErrorIs(t, err, offline)

	hash, err := bcrypt.GenerateFromPassword([]byte("long password"), bcrypt.MinCost)
	require.NoError(t, err)
	blocked := domain.Account{
		User:         domain.User{ID: 1, Status: domain.UserStatusBlocked},
		PasswordHash: string(hash),
	}
	repo.EXPECT().AccountByEmail(ctx, "blocked@b.test").Return(blocked, nil)
	_, _, err = auth.Login(ctx, "blocked@b.test", "long password")
	require.ErrorIs(t, err, domain.Unauthorized)

	active := domain.Account{
		User:         domain.User{ID: 2, Status: domain.UserStatusActive},
		PasswordHash: string(hash),
		Version:      3,
	}
	repo.EXPECT().AccountByEmail(ctx, "active@b.test").Return(active, nil)
	sessions.EXPECT().Save(ctx, gomock.Any(), active.ID, active.Version).Return(offline)
	user, token, err := auth.Login(ctx, "active@b.test", "long password")
	require.Empty(t, token)
	require.Zero(t, user)
	require.ErrorIs(t, err, offline)

	sessions.EXPECT().Lookup(ctx, digest("token")).Return(int64(0), int64(0), offline)
	_, err = auth.Current(ctx, "token")
	require.ErrorIs(t, err, offline)
	sessions.EXPECT().Lookup(ctx, digest("missing")).Return(int64(9), int64(1), nil)
	repo.EXPECT().AccountByID(ctx, int64(9)).Return(domain.Account{}, domain.Missing)
	_, err = auth.Current(ctx, "missing")
	require.ErrorIs(t, err, domain.Unauthorized)

	inactive := domain.Account{User: domain.User{ID: 10, Status: domain.UserStatusBlocked}, Version: 2}
	sessions.EXPECT().Lookup(ctx, digest("inactive")).Return(inactive.ID, inactive.Version, nil)
	repo.EXPECT().AccountByID(ctx, inactive.ID).Return(inactive, nil)
	user, err = auth.Current(ctx, "inactive")
	require.Zero(t, user)
	require.ErrorIs(t, err, domain.Unauthorized)
	sessions.EXPECT().Lookup(ctx, digest("account-error")).Return(int64(11), int64(1), nil)
	repo.EXPECT().AccountByID(ctx, int64(11)).Return(domain.Account{}, offline)
	_, err = auth.Current(ctx, "account-error")
	require.ErrorIs(t, err, offline)

	repo.EXPECT().AccountByID(ctx, int64(12)).Return(domain.Account{}, offline)
	require.ErrorIs(t, auth.ChangePassword(ctx, 12, "old password", "new password"), offline)
	account := domain.Account{
		User:         domain.User{ID: 13},
		PasswordHash: string(hash),
	}
	repo.EXPECT().AccountByID(ctx, account.ID).Return(account, nil).Times(2)
	require.ErrorIs(t, auth.ChangePassword(ctx, account.ID, "wrong password", "new password"), domain.Unauthorized)
	require.ErrorIs(t, auth.ChangePassword(ctx, account.ID, "long password", "short"), domain.Invalid)
}

func TestPersonnelValidationAndRepositoryErrors(t *testing.T) {
	ctx := t.Context()
	repo := NewMockPersonnelRepository(gomock.NewController(t))
	s := NewPersonnel(repo)
	hr := domain.User{Role: domain.RoleHR}
	offline := errors.New("repository unavailable")

	_, err := s.CreateEmployee(ctx, hr, domain.Changes{}, nil)
	require.ErrorIs(t, err, domain.Invalid)
	changes := domain.Changes{FirstName: str("Anna"), LastName: str("Test")}
	badAssignment := domain.Assignment{Department: "IT", Position: "Dev", Grade: "Sr", Start: "2999-01-01", Salary: "10"}
	_, err = s.CreateEmployee(ctx, hr, changes, &badAssignment)
	require.ErrorIs(t, err, domain.Invalid)

	repo.EXPECT().CreateEmployee(ctx, changes, (*domain.Assignment)(nil)).Return(int64(0), offline)
	_, err = s.CreateEmployee(ctx, hr, changes, nil)
	require.ErrorIs(t, err, offline)
	repo.EXPECT().CreateEmployee(ctx, changes, (*domain.Assignment)(nil)).Return(int64(14), nil)
	repo.EXPECT().Employee(ctx, int64(14)).Return(domain.Card{}, offline)
	_, err = s.CreateEmployee(ctx, hr, changes, nil)
	require.ErrorIs(t, err, offline)

	sex := str(" мужской ")
	update := domain.Changes{Sex: sex}
	normalizedUpdate := domain.Changes{Sex: str("Мужской")}
	repo.EXPECT().UpdateEmployee(ctx, int64(1), normalizedUpdate).Return(offline)
	_, err = s.UpdateEmployee(ctx, hr, 1, update)
	require.ErrorIs(t, err, offline)
	repo.EXPECT().UpdateEmployee(ctx, int64(1), normalizedUpdate).Return(nil)
	repo.EXPECT().Employee(ctx, int64(1)).Return(domain.Card{}, offline)
	_, err = s.UpdateEmployee(ctx, hr, 1, update)
	require.ErrorIs(t, err, offline)

	_, _, err = s.Employees(ctx, hr, domain.Filter{Status: "unknown"})
	require.ErrorIs(t, err, domain.Invalid)
	repo.EXPECT().Employees(ctx, gomock.Any()).Return(nil, 0, offline)
	_, _, err = s.Employees(ctx, hr, domain.Filter{})
	require.ErrorIs(t, err, offline)

	for name, assignment := range map[string]domain.Assignment{
		"invalid date":             {Department: "IT", Position: "Dev", Grade: "Sr", Start: "not-a-date", Salary: "1"},
		"invalid salary":           {Department: "IT", Position: "Dev", Grade: "Sr", Start: "2024-01-01", Salary: "-1"},
		"missing directory values": {Start: "2024-01-01", Salary: "1"},
		"already persisted":        {Department: "IT", Position: "Dev", Grade: "Sr", Start: "2024-01-01", Salary: "1", ID: 1},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := s.Assign(ctx, hr, 1, 0, assignment)
			require.ErrorIs(t, err, domain.Invalid)
		})
	}

	validAssignment := domain.Assignment{Department: "IT", Position: "Dev", Grade: "Sr", Start: "2024-01-01", Salary: "1"}
	repo.EXPECT().Assign(ctx, int64(1), int64(0), validAssignment).Return(int64(0), offline)
	_, err = s.Assign(ctx, hr, 1, 0, validAssignment)
	require.ErrorIs(t, err, offline)

	before := time.Now().UTC().Format(time.DateOnly)
	var queriedDate string
	repo.EXPECT().Stats(ctx, gomock.Any()).Do(func(_ context.Context, date string) { queriedDate = date }).Return([]domain.Count(nil), nil)
	report, err := s.Headcount(ctx, hr, "")
	require.NoError(t, err)
	require.Equal(t, queriedDate, report.AsOf)
	require.Contains(t, []string{before, time.Now().UTC().Format(time.DateOnly)}, report.AsOf)
	_, err = s.Headcount(ctx, hr, "2024-99-99")
	require.ErrorIs(t, err, domain.Invalid)
	repo.EXPECT().Stats(ctx, "2024-01-01").Return(nil, offline)
	_, err = s.Headcount(ctx, hr, "2024-01-01")
	require.ErrorIs(t, err, offline)
}

func TestDocumentValidationAndRepositoryErrors(t *testing.T) {
	ctx := t.Context()
	repo := NewMockPersonnelRepository(gomock.NewController(t))
	s := NewPersonnel(repo)
	hr := domain.User{Role: domain.RoleHR}
	employee := domain.User{Role: domain.RoleEmployee, EmployeeID: 1}
	offline := errors.New("repository unavailable")

	_, err := s.Document(ctx, employee, 1, "unknown")
	require.ErrorIs(t, err, domain.Missing)
	repo.EXPECT().Document(ctx, int64(1), "snils").Return(domain.Document{}, offline)
	_, err = s.Document(ctx, employee, 1, "snils")
	require.ErrorIs(t, err, offline)

	require.ErrorIs(t, s.SaveDocument(ctx, hr, 1, "unknown", domain.Document{Number: "123"}), domain.Missing)
	require.ErrorIs(t, s.SaveDocument(ctx, hr, 1, "snils", domain.Document{}), domain.Invalid)
	future := "2999-01-01"
	require.ErrorIs(t, s.SaveDocument(ctx, hr, 1, "snils", domain.Document{Number: "123", IssuedOn: &future}), domain.Invalid)
	require.ErrorIs(t, s.SaveDocument(ctx, hr, 1, "passport", domain.Document{Number: "123"}), domain.Invalid)
	passport := domain.Document{Number: "123", Series: "1234", IssuedBy: "Police", IssuedOn: str("2010-01-01")}
	repo.EXPECT().SaveDocument(ctx, int64(1), "passport", passport).Return(offline)
	require.ErrorIs(t, s.SaveDocument(ctx, hr, 1, "passport", passport), offline)

	require.ErrorIs(t, s.DeleteDocument(ctx, hr, 1, "unknown"), domain.Missing)
	repo.EXPECT().DeleteDocument(ctx, int64(1), "snils").Return(offline)
	require.ErrorIs(t, s.DeleteDocument(ctx, hr, 1, "snils"), offline)
}

func TestAdminValidationAndRepositoryErrors(t *testing.T) {
	ctx := t.Context()
	repo := NewMockAdminRepository(gomock.NewController(t))
	s := NewAdmin(repo)
	admin := domain.User{Role: domain.RoleAdmin}
	offline := errors.New("repository unavailable")

	_, _, err := s.Invite(ctx, admin, 1, "bad email")
	require.ErrorIs(t, err, domain.Invalid)
	_, _, err = s.Invite(ctx, admin, 0, "a@b.test")
	require.ErrorIs(t, err, domain.Invalid)
	repo.EXPECT().Invite(ctx, int64(1), "a@b.test", gomock.Any()).Return(int64(0), offline)
	id, token, err := s.Invite(ctx, admin, 1, "a@b.test")
	require.Zero(t, id)
	require.Empty(t, token)
	require.ErrorIs(t, err, offline)

	require.ErrorIs(t, s.ChangeStatus(ctx, admin, 1, "unknown"), domain.Invalid)
	repo.EXPECT().ChangeAccess(ctx, int64(1), "", string(domain.UserStatusBlocked)).Return(offline)
	require.ErrorIs(t, s.ChangeStatus(ctx, admin, 1, domain.UserStatusBlocked), offline)
	repo.EXPECT().Accounts(ctx, "", "", "", 20, 0).Return(nil, 0, offline)
	_, _, err = s.Accounts(ctx, admin, "", "", "", 20, 0)
	require.ErrorIs(t, err, offline)
	repo.EXPECT().Invitations(ctx).Return(nil, offline)
	_, err = s.Invitations(ctx, admin)
	require.ErrorIs(t, err, offline)
	repo.EXPECT().RevokeInvite(ctx, int64(3)).Return(offline)
	require.ErrorIs(t, s.RevokeInvite(ctx, admin, 3), offline)
	repo.EXPECT().UserStats(ctx).Return(domain.UserStatistics{}, offline)
	_, err = s.UserStats(ctx, admin)
	require.ErrorIs(t, err, offline)
}
