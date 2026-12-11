package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"hr-information-system/internal/domain"
)

func str(s string) *string { return &s }

func TestEmployeeCard(t *testing.T) {
	ctx := t.Context()
	repo := NewMockPersonnelRepository(gomock.NewController(t))
	s := NewPersonnel(repo)
	hr := domain.User{Role: domain.RoleHR}
	owner := domain.User{Role: domain.RoleEmployee, EmployeeID: 42}
	id := int64(42)
	card := domain.Card{Employee: domain.Employee{ID: id}}
	input := domain.Changes{FirstName: str(" Anna "), LastName: str("Test"), Sex: str("женский"), Phone: str("8 (912) 345-67-89")}
	normalized := domain.Changes{FirstName: str("Anna"), LastName: str("Test"), Sex: str("Женский"), Phone: str("+79123456789")}
	gomock.InOrder(repo.EXPECT().CreateEmployee(ctx, normalized, nil).Return(id, nil), repo.EXPECT().Employee(ctx, id).Return(card, nil))
	got, err := s.CreateEmployee(ctx, hr, input, nil)
	require.NoError(t, err)
	require.Equal(t, card, got)
	changes := domain.Changes{About: str("hello")}
	gomock.InOrder(repo.EXPECT().UpdateEmployee(ctx, id, changes), repo.EXPECT().Employee(ctx, id).Return(card, nil))
	got, err = s.UpdateEmployee(ctx, owner, id, changes)
	require.NoError(t, err)
	require.Equal(t, card, got)
	_, err = s.UpdateEmployee(ctx, owner, id, input)
	require.ErrorIs(t, err, domain.Forbidden)
	_, err = s.Employee(ctx, owner, id+1)
	require.ErrorIs(t, err, domain.Forbidden)
	repo.EXPECT().Employee(ctx, id).Return(card, nil)
	got, err = s.Employee(ctx, owner, id)
	require.NoError(t, err)
	require.Equal(t, card, got)
	f := domain.Filter{Status: "active", Limit: 4}
	expected := f
	expected.Sort = "last_name"
	expected.Order = "asc"
	repo.EXPECT().Employees(ctx, expected).Return([]domain.Card{card}, 8, nil)
	cards, total, err := s.Employees(ctx, hr, f)
	require.NoError(t, err)
	require.Equal(t, 8, total)
	require.Equal(t, []domain.Card{card}, cards)
	require.ErrorIs(t, s.DeleteEmployee(ctx, owner, id), domain.Forbidden)
	repo.EXPECT().DeleteEmployee(ctx, id).Return(domain.Conflict)
	require.ErrorIs(t, s.DeleteEmployee(ctx, hr, id), domain.Conflict)
}

func TestInvalidCards(t *testing.T) {
	s := NewPersonnel(NewMockPersonnelRepository(gomock.NewController(t)))
	for name, change := range map[string]domain.Changes{
		"blank name": {FirstName: str(" ")}, "unknown sex": {Sex: str("other")}, "future birth": {BirthDate: str("2999-01-01")}, "short phone": {Phone: str("123")}, "foreign phone": {Phone: str("+77011234567")},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := s.UpdateEmployee(t.Context(), domain.User{Role: domain.RoleHR}, 1, change)
			require.ErrorIs(t, err, domain.Invalid)
		})
	}
}

func TestAssignmentsAndReports(t *testing.T) {
	ctx := t.Context()
	repo := NewMockPersonnelRepository(gomock.NewController(t))
	s := NewPersonnel(repo)
	hr := domain.User{Role: domain.RoleHR}
	id, previous := int64(42), int64(7)
	a := domain.Assignment{Department: "IT", Position: "Dev", Grade: "Sr", Salary: "100.50", Start: "2024-01-01"}
	repo.EXPECT().Assign(ctx, id, previous, a).Return(int64(8), nil)
	assigned, err := s.Assign(ctx, hr, id, previous, a)
	require.NoError(t, err)
	require.Equal(t, int64(8), assigned.ID)
	require.Equal(t, id, assigned.EmployeeID)
	repo.EXPECT().History(ctx, id).Return([]domain.Assignment{assigned}, nil)
	history, err := s.History(ctx, hr, id)
	require.NoError(t, err)
	require.Equal(t, []domain.Assignment{assigned}, history)
	today := time.Now().UTC()
	for _, offset := range []int{0, 14} {
		last := today.AddDate(0, 0, offset).Format(time.DateOnly)
		repo.EXPECT().Terminate(ctx, id, assigned.ID, last)
		require.NoError(t, s.Terminate(ctx, hr, id, assigned.ID, last))
	}
	for _, offset := range []int{-1, 15} {
		last := today.AddDate(0, 0, offset).Format(time.DateOnly)
		require.ErrorIs(t, s.Terminate(ctx, hr, id, assigned.ID, last), domain.Invalid)
	}
	require.ErrorIs(t, s.Terminate(ctx, hr, id, 0, "2024-01-01"), domain.Invalid)
	counts := []domain.Count{{Code: "IT", Count: 3}, {Code: "HR", Count: 2}}
	repo.EXPECT().Stats(ctx, a.Start).Return(counts, nil)
	report, err := s.Headcount(ctx, hr, a.Start)
	require.NoError(t, err)
	require.Equal(t, domain.Headcount{AsOf: a.Start, Total: 5, Departments: counts}, report)
	a.Salary = "-1"
	_, err = s.Assign(ctx, hr, id, previous, a)
	require.ErrorIs(t, err, domain.Invalid)
}

func TestDocumentsAndDirectories(t *testing.T) {
	ctx := t.Context()
	repo := NewMockPersonnelRepository(gomock.NewController(t))
	s := NewPersonnel(repo)
	hr := domain.User{Role: domain.RoleHR}
	owner := domain.User{Role: domain.RoleEmployee, EmployeeID: 1}
	id := int64(1)
	doc := domain.Document{Number: "123"}
	require.ErrorIs(t, s.SaveDocument(ctx, hr, id, "passport", doc), domain.Invalid)
	require.ErrorIs(t, s.SaveDocument(ctx, owner, id, "snils", doc), domain.Forbidden)
	repo.EXPECT().SaveDocument(ctx, id, "snils", doc)
	require.NoError(t, s.SaveDocument(ctx, hr, id, "snils", doc))
	repo.EXPECT().Document(ctx, id, "snils").Return(doc, nil)
	got, err := s.Document(ctx, owner, id, "snils")
	require.NoError(t, err)
	require.Equal(t, doc, got)
	repo.EXPECT().DeleteDocument(ctx, id, "snils")
	require.NoError(t, s.DeleteDocument(ctx, hr, id, "snils"))
	entry := domain.DirectoryEntry{Code: "IT", Name: "Development"}
	repo.EXPECT().SaveEntry(ctx, "departments", entry, true)
	require.NoError(t, s.SaveEntry(ctx, hr, "departments", entry, true))
	repo.EXPECT().Directory(ctx, "departments").Return([]domain.DirectoryEntry{entry}, nil)
	entries, err := s.Directory(ctx, "departments")
	require.NoError(t, err)
	require.Equal(t, []domain.DirectoryEntry{entry}, entries)
	repo.EXPECT().DeleteEntry(ctx, "departments", "IT")
	require.NoError(t, s.DeleteEntry(ctx, hr, "departments", "IT"))
	entry.Code = "a/b"
	require.ErrorIs(t, s.SaveEntry(ctx, hr, "departments", entry, true), domain.Invalid)
}

func TestUpdateEmployeeCanClearOptionalFields(t *testing.T) {
	repo := NewMockPersonnelRepository(gomock.NewController(t))
	hr := domain.User{Role: domain.RoleHR}
	id := int64(42)
	changes := domain.Changes{Sex: str(" "), Phone: str("")}
	expected := domain.Changes{Sex: str(""), Phone: str("")}
	card := domain.Card{Employee: domain.Employee{ID: id}}
	gomock.InOrder(
		repo.EXPECT().UpdateEmployee(t.Context(), id, expected),
		repo.EXPECT().Employee(t.Context(), id).Return(card, nil),
	)
	got, err := NewPersonnel(repo).UpdateEmployee(t.Context(), hr, id, changes)
	require.NoError(t, err)
	require.Equal(t, card, got)
}

func TestDateInRange(t *testing.T) {
	latest := time.Date(2028, time.December, 9, 0, 0, 0, 0, time.UTC)
	for _, date := range []string{"2010-01-01", "2028-02-29", "2028-12-09"} {
		require.True(t, dateInRange(date, earliestPersonnelDate, latest), date)
	}
	for _, date := range []string{"2009-12-31", "2027-02-29", "2028-12-10"} {
		require.False(t, dateInRange(date, earliestPersonnelDate, latest), date)
	}
}

func TestBirthDateBounds(t *testing.T) {
	now := time.Date(2026, time.December, 9, 0, 0, 0, 0, time.UTC)
	for _, date := range []string{"1925-12-10", "2000-02-29", "2010-12-09"} {
		require.NoError(t, validateBirthDate(&date, now), date)
	}
	for _, date := range []string{"1925-12-09", "2009-02-29", "2010-12-10"} {
		require.ErrorIs(t, validateBirthDate(&date, now), domain.Invalid, date)
	}
}
