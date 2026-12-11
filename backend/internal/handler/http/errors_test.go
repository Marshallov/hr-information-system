package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"hr-information-system/internal/config"
	"hr-information-system/internal/domain"
)

func TestRejectedSession(t *testing.T) {
	token := strings.Repeat("a", 64)
	for _, tc := range []struct {
		name, cookie string
		lookupErr    error
		status       int
		message      string
	}{
		{"invalid cookie length", "short", nil, 401, domain.Unauthorized.Error()},
		{"expired session", token, domain.Unauthorized, 401, domain.Unauthorized.Error()},
		{"session store unavailable", token, errors.New("private connection details"), 503, "Сервис временно недоступен"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			auth := NewMockAuthentication(ctrl)
			if tc.lookupErr != nil {
				auth.EXPECT().Current(gomock.Any(), tc.cookie).Return(domain.User{}, tc.lookupErr)
			}
			router := NewRouter(auth, NewMockPersonnelService(ctrl), nil, nil, zap.NewNop(), false, config.Author{})
			req := httptest.NewRequest(http.MethodGet, "/api/v1/employees/42", nil)
			req.AddCookie(&http.Cookie{Name: "hris_session", Value: tc.cookie})
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			require.Equal(t, tc.status, w.Code)
			require.Equal(t, "application/json", w.Header().Get("Content-Type"))
			var response struct {
				Error struct {
					Status  int
					Message string
				}
			}
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
			require.Equal(t, tc.status, response.Error.Status)
			require.Equal(t, tc.message, response.Error.Message)
		})
	}
}

func TestLoginFailureDoesNotIssueCookie(t *testing.T) {
	auth := NewMockAuthentication(gomock.NewController(t))
	auth.EXPECT().Login(gomock.Any(), "a@b.test", "password").Return(domain.User{}, "", domain.Unauthorized)
	router := NewRouter(auth, nil, nil, nil, zap.NewNop(), true, config.Author{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"a@b.test","password":"password"}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusUnauthorized, w.Code)
	require.Empty(t, w.Header().Values("Set-Cookie"))
}

func TestRejectInvalidRegistrationBody(t *testing.T) {
	for _, tc := range []struct{ name, body string }{
		{"empty", ""}, {"null object", "null"}, {"truncated", `{"token":`}, {"two objects", `{} {}`}, {"oversized", `{"token":"` + strings.Repeat("a", 65536) + `"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			router := NewRouter(NewMockAuthentication(gomock.NewController(t)), nil, nil, nil, zap.NewNop(), false, config.Author{})
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(tc.body)))
			require.Equal(t, http.StatusBadRequest, w.Code)
		})
	}
}
