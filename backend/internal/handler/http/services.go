package httpapi

import (
	"context"

	"hr-information-system/internal/domain"
)

type Authentication interface {
	Register(ctx context.Context, inviteToken, password string) error
	Login(ctx context.Context, email, password string) (domain.User, string, error)
	Current(ctx context.Context, sessionToken string) (domain.User, error)
	Logout(ctx context.Context, sessionToken string) error
	ChangePassword(ctx context.Context, userID int64, old, new string) error
}

type PersonnelService interface {
	Directory(ctx context.Context, name string) ([]domain.DirectoryEntry, error)
	SaveEntry(ctx context.Context, actor domain.User, name string, v domain.DirectoryEntry, create bool) error
	DeleteEntry(ctx context.Context, actor domain.User, name, code string) error
	Document(ctx context.Context, actor domain.User, id int64, kind string) (domain.Document, error)
	SaveDocument(ctx context.Context, actor domain.User, id int64, kind string, doc domain.Document) error
	DeleteDocument(ctx context.Context, actor domain.User, id int64, kind string) error
	CreateEmployee(ctx context.Context, actor domain.User, v domain.Changes, first *domain.Assignment) (domain.Card, error)
	Employees(ctx context.Context, actor domain.User, filter domain.Filter) ([]domain.Card, int, error)
	Employee(ctx context.Context, actor domain.User, id int64) (domain.Card, error)
	UpdateEmployee(ctx context.Context, actor domain.User, id int64, changes domain.Changes) (domain.Card, error)
	DeleteEmployee(ctx context.Context, actor domain.User, id int64) error
	History(ctx context.Context, actor domain.User, id int64) ([]domain.Assignment, error)
	Assign(ctx context.Context, actor domain.User, id, previous int64, assignment domain.Assignment) (domain.Assignment, error)
	Terminate(ctx context.Context, actor domain.User, id, assignment int64, last string) error
	Headcount(ctx context.Context, actor domain.User, date string) (domain.Headcount, error)
}

type Administration interface {
	Invite(ctx context.Context, actor domain.User, id int64, email string) (int64, string, error)
	Accounts(ctx context.Context, actor domain.User, q, role, status string, limit, offset int) ([]domain.User, int, error)
	ChangeRole(ctx context.Context, actor domain.User, id int64, role domain.Role) error
	ChangeStatus(ctx context.Context, actor domain.User, id int64, status domain.UserStatus) error
	Invitations(ctx context.Context, actor domain.User) ([]domain.Invitation, error)
	RevokeInvite(ctx context.Context, actor domain.User, id int64) error
	UserStats(ctx context.Context, actor domain.User) (domain.UserStatistics, error)
}

type Readiness interface {
	Ready(ctx context.Context) error
}
