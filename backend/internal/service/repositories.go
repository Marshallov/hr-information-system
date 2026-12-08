package service

import (
	"context"

	"hr-information-system/internal/domain"
)

type PersonnelRepository interface {
	Employee(c context.Context, id int64) (domain.Card, error)
	Employees(c context.Context, f domain.Filter) ([]domain.Card, int, error)
	CreateEmployee(c context.Context, v domain.Changes, first *domain.Assignment) (id int64, err error)
	UpdateEmployee(c context.Context, id int64, v domain.Changes) error
	DeleteEmployee(c context.Context, id int64) error
	History(c context.Context, id int64) ([]domain.Assignment, error)
	Assign(c context.Context, id, previous int64, v domain.Assignment) (key int64, err error)
	Terminate(c context.Context, id, assignment int64, last string) error
	Directory(c context.Context, name string) ([]domain.DirectoryEntry, error)
	SaveEntry(c context.Context, name string, v domain.DirectoryEntry, create bool) error
	DeleteEntry(c context.Context, name, code string) error
	Document(c context.Context, id int64, kind string) (v domain.Document, err error)
	SaveDocument(c context.Context, id int64, kind string, v domain.Document) error
	DeleteDocument(c context.Context, id int64, kind string) error
	Stats(c context.Context, date string) ([]domain.Count, error)
}

type IdentityRepository interface {
	AccountByEmail(c context.Context, email string) (domain.Account, error)
	AccountByID(c context.Context, id int64) (domain.Account, error)
	Password(c context.Context, id int64, oldHash, newHash string) error
	Bootstrap(c context.Context, email, hash, role string) error
	Register(c context.Context, digest, hash string) error
}

type AdminRepository interface {
	Invite(c context.Context, id int64, email, digest string) (int64, error)
	Invitations(c context.Context) ([]domain.Invitation, error)
	RevokeInvite(c context.Context, id int64) error
	Accounts(c context.Context, q, role, status string, limit, offset int) ([]domain.User, int, error)
	ChangeAccess(c context.Context, id int64, role, status string) error
	UserStats(c context.Context) (domain.UserStatistics, error)
}

type SessionRepository interface {
	Save(ctx context.Context, token string, id, version int64) error
	Lookup(ctx context.Context, token string) (int64, int64, error)
	Remove(ctx context.Context, token string) error
}
