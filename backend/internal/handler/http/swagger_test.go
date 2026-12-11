package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"hr-information-system/internal/config"
)

func TestOpenAPIMatchesRouter(t *testing.T) {
	data, err := docs.ReadFile("swagger/openapi.yaml")
	require.NoError(t, err)
	spec, err := openapi3.NewLoader().LoadFromData(data)
	require.NoError(t, err)
	require.NoError(t, spec.Validate(t.Context()))

	documented := map[string]bool{}
	for path, item := range spec.Paths.Map() {
		for method, op := range item.Operations() {
			require.NotEmpty(t, op.OperationID)
			documented[method+" "+path] = true
		}
	}
	actual := map[string]bool{}
	router := (&API{log: zap.NewNop()}).routes(config.Author{})
	err = chi.Walk(router, func(method, path string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if strings.HasPrefix(path, "/api/v1/") || path == "/healthz" || path == "/readyz" {
			actual[method+" "+path] = true
		}
		return nil
	})
	require.NoError(t, err)
	require.Equal(t, actual, documented)
}

func TestSwaggerResources(t *testing.T) {
	router := chi.NewRouter()
	mountSwagger(router)
	for _, tc := range []struct{ path, contentType, marker string }{
		{"/swagger/", "text/html", "swagger-ui-bundle.js"},
		{"/swagger/init.js", "javascript", "./openapi.yaml"},
		{"/swagger/swagger-ui.css", "text/css", ".swagger-ui"},
		{"/swagger/swagger-ui-bundle.js", "javascript", "SwaggerUIBundle"},
		{"/swagger/openapi.yaml", "application/yaml", "/api/v1/auth/login"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
			require.Equal(t, http.StatusOK, w.Code)
			require.Contains(t, w.Header().Get("Content-Type"), tc.contentType)
			require.Contains(t, w.Body.String(), tc.marker)
		})
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/swagger", nil))
	require.Equal(t, http.StatusPermanentRedirect, w.Code)
	require.Equal(t, "/swagger/", w.Header().Get("Location"))
}
