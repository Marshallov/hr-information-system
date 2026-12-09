package httpapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"hr-information-system/internal/config"
	"hr-information-system/internal/domain"
)

type routeMocks struct {
	auth   *MockAuthentication
	hr     *MockPersonnelService
	admin  *MockAdministration
	health *MockReadiness
	actor  domain.User
}

func TestRoutes(t *testing.T) {
	ctx := gomock.Any()
	token := strings.Repeat("a", 64)
	card := domain.Card{Employee: domain.Employee{ID: 42}}
	entry := domain.DirectoryEntry{Code: "IT", Name: "Development"}
	doc := domain.Document{Number: "123"}
	assign := domain.Assignment{Start: "2024-01-01", Salary: "100"}
	name := "Anna"
	changes := domain.Changes{FirstName: &name}
	for _, tc := range []struct {
		method, path, body string
		role               domain.Role
		status             int
		contains           string
		expect             func(routeMocks)
	}{
		{"GET", "/healthz", "", "", 200, "", nil},
		{"GET", "/readyz", "", "", 200, "", func(m routeMocks) { m.health.EXPECT().Ready(ctx).Return(nil) }},
		{"GET", "/readyz", "", "", 503, "Сервис", func(m routeMocks) { m.health.EXPECT().Ready(ctx).Return(errors.New("offline")) }},
		{"POST", "/auth/register", `{"token":"invite","password":"secret"}`, "", 201, "", func(m routeMocks) { m.auth.EXPECT().Register(ctx, "invite", "secret") }},
		{"POST", "/auth/login", `{"email":"a@b.test","password":"secret"}`, "", 200, "a@b.test", func(m routeMocks) {
			m.auth.EXPECT().Login(ctx, "a@b.test", "secret").Return(domain.User{Email: "a@b.test"}, token, nil)
		}},
		{"GET", "/auth/me", "", "employee", 200, "employee", nil},
		{"POST", "/auth/logout", "", "employee", 204, "", func(m routeMocks) { m.auth.EXPECT().Logout(ctx, token) }},
		{"PUT", "/auth/password", `{"currentPassword":"old","newPassword":"new"}`, "employee", 204, "", func(m routeMocks) { m.auth.EXPECT().ChangePassword(ctx, int64(7), "old", "new") }},
		{"GET", "/about", "", "employee", 200, "Author", nil},
		{"GET", "/employees?q=Ann&page=2&page_size=5", "", "hr", 200, `"total":11`, func(m routeMocks) {
			m.hr.EXPECT().Employees(ctx, m.actor, domain.Filter{Query: "Ann", Limit: 5, Offset: 5}).Return([]domain.Card{card}, 11, nil)
		}},
		{"POST", "/employees", `{"firstName":"Anna"}`, "hr", 201, `"id":42`, func(m routeMocks) { m.hr.EXPECT().CreateEmployee(ctx, m.actor, changes, nil).Return(card, nil) }},
		{"GET", "/employees/42", "", "employee", 200, `"id":42`, func(m routeMocks) { m.hr.EXPECT().Employee(ctx, m.actor, int64(42)).Return(card, nil) }},
		{"PATCH", "/employees/42", `{"firstName":"Anna"}`, "hr", 200, `"id":42`, func(m routeMocks) { m.hr.EXPECT().UpdateEmployee(ctx, m.actor, int64(42), changes).Return(card, nil) }},
		{"DELETE", "/employees/42", "", "hr", 204, "", func(m routeMocks) { m.hr.EXPECT().DeleteEmployee(ctx, m.actor, int64(42)) }},
		{"GET", "/employees/42/assignments", "", "employee", 200, "100", func(m routeMocks) {
			m.hr.EXPECT().History(ctx, m.actor, int64(42)).Return([]domain.Assignment{assign}, nil)
		}},
		{"POST", "/employees/42/assignments", `{"salary":"100","startDate":"2024-01-01"}`, "hr", 201, "100", func(m routeMocks) {
			m.hr.EXPECT().Assign(ctx, m.actor, int64(42), int64(0), assign).Return(assign, nil)
		}},
		{"POST", "/employees/42/transfers", `{"previousAssignmentId":9,"effectiveDate":"2024-01-01","salary":"100"}`, "hr", 201, "100", func(m routeMocks) {
			m.hr.EXPECT().Assign(ctx, m.actor, int64(42), int64(9), assign).Return(assign, nil)
		}},
		{"POST", "/employees/42/termination", `{"assignmentId":9,"lastWorkingDay":"2024-01-01"}`, "hr", 204, "", func(m routeMocks) { m.hr.EXPECT().Terminate(ctx, m.actor, int64(42), int64(9), "2024-01-01") }},
		{"GET", "/employees/42/documents/snils", "", "employee", 200, "123", func(m routeMocks) { m.hr.EXPECT().Document(ctx, m.actor, int64(42), "snils").Return(doc, nil) }},
		{"PUT", "/employees/42/documents/snils", `{"number":"123"}`, "hr", 200, "123", func(m routeMocks) { m.hr.EXPECT().SaveDocument(ctx, m.actor, int64(42), "snils", doc) }},
		{"DELETE", "/employees/42/documents/snils", "", "hr", 204, "", func(m routeMocks) { m.hr.EXPECT().DeleteDocument(ctx, m.actor, int64(42), "snils") }},
		{"GET", "/directories/grades", "", "employee", 200, "Development", func(m routeMocks) { m.hr.EXPECT().Directory(ctx, "grades").Return([]domain.DirectoryEntry{entry}, nil) }},
		{"POST", "/directories/grades", `{"code":"IT","name":"Development"}`, "hr", 201, "Development", func(m routeMocks) { m.hr.EXPECT().SaveEntry(ctx, m.actor, "grades", entry, true) }},
		{"PATCH", "/directories/grades/IT", `{"name":"Development"}`, "hr", 200, "IT", func(m routeMocks) { m.hr.EXPECT().SaveEntry(ctx, m.actor, "grades", entry, false) }},
		{"DELETE", "/directories/grades/IT", "", "hr", 204, "", func(m routeMocks) { m.hr.EXPECT().DeleteEntry(ctx, m.actor, "grades", "IT") }},
		{"GET", "/statistics/headcount?as_of=2024-01-01", "", "hr", 200, `"total":3`, func(m routeMocks) {
			m.hr.EXPECT().Headcount(ctx, m.actor, "2024-01-01").Return(domain.Headcount{Total: 3}, nil)
		}},
		{"GET", "/admin/users?q=a&role=hr&status=active&page=3&page_size=4", "", "admin", 200, `"total":10`, func(m routeMocks) {
			m.admin.EXPECT().Accounts(ctx, m.actor, "a", "hr", "active", 4, 8).Return(nil, 10, nil)
		}},
		{"PATCH", "/admin/users/42/role", `{"roleCode":"hr"}`, "admin", 204, "", func(m routeMocks) { m.admin.EXPECT().ChangeRole(ctx, m.actor, int64(42), domain.RoleHR) }},
		{"PATCH", "/admin/users/42/status", `{"statusCode":"blocked"}`, "admin", 204, "", func(m routeMocks) { m.admin.EXPECT().ChangeStatus(ctx, m.actor, int64(42), domain.UserStatusBlocked) }},
		{"POST", "/admin/invitations", `{"employeeId":42,"email":"a@b.test"}`, "admin", 201, "invite-token", func(m routeMocks) {
			m.admin.EXPECT().Invite(ctx, m.actor, int64(42), "a@b.test").Return(int64(1), "invite-token", nil)
		}},
		{"GET", "/admin/invitations", "", "admin", 200, `"id":2`, func(m routeMocks) {
			m.admin.EXPECT().Invitations(ctx, m.actor).Return([]domain.Invitation{{ID: 2}}, nil)
		}},
		{"DELETE", "/admin/invitations/42", "", "admin", 204, "", func(m routeMocks) { m.admin.EXPECT().RevokeInvite(ctx, m.actor, int64(42)) }},
		{"GET", "/admin/statistics/users", "", "admin", 200, `"total":4`, func(m routeMocks) {
			m.admin.EXPECT().UserStats(ctx, m.actor).Return(domain.UserStatistics{Total: 4}, nil)
		}},
		{"GET", "/admin/roles", "", "admin", 200, `["employee","hr","admin"]`, nil},
		{"GET", "/admin/user-statuses", "", "admin", 200, `["active","blocked"]`, nil},
		{"GET", "/admin/users", "", "hr", 403, "Недостаточно", nil},
		{"GET", "/employees", "", "", 401, "сессия", nil},
		{"POST", "/auth/login", `{"typo":"x"}`, "", 400, "JSON", nil},
		{"GET", "/employees/not-an-id", "", "hr", 422, "данные", nil},
		{"GET", "/employees?page=0", "", "hr", 422, "данные", nil},
		{"DELETE", "/employees/42", "", "hr", 409, "история", func(m routeMocks) {
			m.hr.EXPECT().DeleteEmployee(ctx, m.actor, int64(42)).Return(domain.Explain(domain.Conflict, "история"))
		}},
		{"GET", "/unknown", "", "", 404, "найдена", nil},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := routeMocks{NewMockAuthentication(ctrl), NewMockPersonnelService(ctrl), NewMockAdministration(ctrl), NewMockReadiness(ctrl), domain.User{ID: 7, Role: tc.role}}
			path := tc.path
			if path != "/readyz" && path != "/healthz" {
				path = "/api/v1" + path
			}
			req := httptest.NewRequest(tc.method, path, strings.NewReader(tc.body))
			if tc.role != "" {
				req.AddCookie(&http.Cookie{Name: "hris_session", Value: token})
				m.auth.EXPECT().Current(ctx, token).Return(m.actor, nil)
			}
			if tc.expect != nil {
				tc.expect(m)
			}
			w := httptest.NewRecorder()
			NewRouter(m.auth, m.hr, m.admin, m.health, zap.NewNop(), true, config.Author{FullName: "Author"}).ServeHTTP(w, req)
			if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.contains) {
				t.Fatalf("status %d, body %s", w.Code, w.Body)
			}
			if tc.status == 204 && w.Body.Len() != 0 {
				t.Fatal("expected empty response")
			}
			if tc.path == "/auth/login" && tc.status == 200 || tc.path == "/auth/password" || tc.path == "/auth/logout" {
				cookies := w.Result().Cookies()
				if len(cookies) != 1 {
					t.Fatal("missing session cookie")
				}
				c := cookies[0]
				if !c.HttpOnly || !c.Secure || c.Path != "/api/v1" || c.SameSite != http.SameSiteStrictMode || c.Name != "hris_session" {
					t.Fatal("invalid cookie attributes")
				}
				if tc.path == "/auth/login" {
					if c.Value != token || c.MaxAge != int(domain.SessionLifetime.Seconds()) {
						t.Fatal("invalid session cookie")
					}
				} else if c.MaxAge >= 0 {
					t.Fatal("cookie not expired")
				}
			}
		})
	}
}
