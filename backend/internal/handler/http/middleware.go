package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	mw "github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"

	"hr-information-system/internal/domain"
)

type accountKey struct{}

// Bound database and Redis waits independently of HTTP socket timeouts.
func requestDeadline(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (a *API) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		writer := mw.NewWrapResponseWriter(w, r.ProtoMajor)
		writer.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(writer, r)
		a.log.Info("http",
			zap.String("route", chi.RouteContext(r.Context()).RoutePattern()),
			zap.String("method", r.Method),
			zap.Int("status", writer.Status()),
			zap.Duration("duration", time.Since(start)),
		)
	})
}

func current(r *http.Request) domain.User {
	return r.Context().Value(accountKey{}).(domain.User)
}

func (a *API) session(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, e := r.Cookie("hris_session")
		if e != nil || len(cookie.Value) != 64 {
			a.fail(w, domain.Unauthorized)
			return
		}

		u, e := a.auth.Current(r.Context(), cookie.Value)
		if e != nil {
			a.fail(w, e)
			return
		}

		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), accountKey{}, u)))
	})
}

func (a *API) role(role domain.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if current(r).Role != role {
				a.fail(w, domain.Forbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
