package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	chiMW "github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"

	"hr-information-system/internal/config"
	"hr-information-system/internal/domain"
)

type API struct {
	auth      Authentication
	personnel PersonnelService
	admin     Administration
	health    Readiness
	log       *zap.Logger
	secure    bool
}

type endpoint func(http.ResponseWriter, *http.Request) error

func send(w http.ResponseWriter, status int, value any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(value)
}

func body[T any](w http.ResponseWriter, r *http.Request, v *T) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536))
	d.DisallowUnknownFields()
	if e := d.Decode(&v); e != nil || v == nil {
		return domain.BadRequest
	}
	if d.Decode(new(any)) != io.EOF {
		return domain.BadRequest
	}
	return nil
}

func (a *API) fail(w http.ResponseWriter, err error) {
	code := 503
	message := "Сервис временно недоступен"
	for k, v := range map[error]int{
		domain.BadRequest:   400,
		domain.Invalid:      422,
		domain.Missing:      404,
		domain.Conflict:     409,
		domain.Unauthorized: 401,
		domain.Forbidden:    403,
	} {
		if errors.Is(err, k) {
			code = v
			message = k.Error()
			var problem *domain.Problem
			if errors.As(err, &problem) {
				message = problem.Message
			}
			break
		}
	}
	if code == 503 {
		a.log.Error("backend operation failed", zap.String("error_type", fmt.Sprintf("%T", err)))
	}
	send(w, code, map[string]any{"error": map[string]any{"status": code, "message": message}})
}

func (a *API) wrap(fn endpoint) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := fn(w, r); err != nil {
			a.fail(w, err)
		}
	}
}

func id(r *http.Request, key string) (int64, error) {
	v, e := strconv.ParseInt(chi.URLParam(r, key), 10, 64)
	if e != nil || v <= 0 {
		return 0, domain.Invalid
	}
	return v, nil
}

func page(r *http.Request) (int, int, error) {
	read := func(k string, d int) (int, error) {
		s := r.URL.Query().Get(k)
		if s == "" {
			return d, nil
		}

		v, e := strconv.Atoi(s)
		if e != nil || v < 1 || v > 10000000 {
			return 0, domain.Invalid
		}
		return v, nil
	}

	n, e := read("page", 1)
	if e != nil {
		return 0, 0, e
	}

	sz, e := read("page_size", 20)
	if sz > 100 {
		return 0, 0, domain.Invalid
	}
	return n, sz, e
}

func NewRouter(auth Authentication, personnel PersonnelService, admin Administration, health Readiness, log *zap.Logger, secure bool, author config.Author) http.Handler {
	a := &API{auth: auth, personnel: personnel, admin: admin, health: health, log: log, secure: secure}
	return http.NewCrossOriginProtection().Handler(a.routes(author))
}

func (a *API) routes(author config.Author) chi.Router {
	r := chi.NewRouter()
	r.Use(a.logging, chiMW.Recoverer)
	mountSwagger(r)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "../frontend/public/index.html") })
	for _, file := range []string{"app.js", "ui.js", "hr.js", "admin.js", "style.css"} {
		r.Get("/assets/"+file, func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "../frontend/public/"+file) })
	}

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	r.Get("/readyz", a.wrap(func(w http.ResponseWriter, r *http.Request) error {
		c, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if e := a.health.Ready(c); e != nil {
			return e
		}

		w.WriteHeader(200)
		return nil
	}))

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(requestDeadline)
		r.Post("/auth/register", a.wrap(a.register))
		r.Post("/auth/login", a.wrap(a.login))

		r.Group(func(r chi.Router) {
			r.Use(a.session)
			r.Get("/about", a.wrap(func(w http.ResponseWriter, _ *http.Request) error { return send(w, 200, author) }))

			r.Get("/auth/me", a.wrap(a.me))
			r.Post("/auth/logout", a.wrap(a.logout))
			r.Put("/auth/password", a.wrap(a.password))

			r.Get("/directories/{dir}", a.wrap(a.directory))
			r.Get("/employees/{id}", a.wrap(a.employee))
			r.Patch("/employees/{id}", a.wrap(a.patch))
			r.Get("/employees/{id}/assignments", a.wrap(a.history))
			r.Get("/employees/{id}/documents/{kind}", a.wrap(a.document))

			r.Group(func(r chi.Router) {
				r.Use(a.role(domain.RoleHR))
				r.Get("/employees", a.wrap(a.employees))
				r.Post("/employees", a.wrap(a.create))
				r.Delete("/employees/{id}", a.wrap(a.remove))
				r.Post("/employees/{id}/assignments", a.wrap(a.assign))
				r.Post("/employees/{id}/transfers", a.wrap(a.transfer))
				r.Post("/employees/{id}/termination", a.wrap(a.terminate))
				r.Put("/employees/{id}/documents/{kind}", a.wrap(a.document))
				r.Delete("/employees/{id}/documents/{kind}", a.wrap(a.document))

				r.Post("/directories/{dir}", a.wrap(a.directory))
				r.Patch("/directories/{dir}/{code}", a.wrap(a.directory))
				r.Delete("/directories/{dir}/{code}", a.wrap(a.directory))
				r.Get("/statistics/headcount", a.wrap(a.stats))
			})

			r.Route("/admin", func(r chi.Router) {
				r.Use(a.role(domain.RoleAdmin))
				r.Get("/users", a.wrap(a.users))
				r.Patch("/users/{id}/role", a.wrap(a.changeRole))
				r.Patch("/users/{id}/status", a.wrap(a.changeStatus))

				r.Get("/invitations", a.wrap(a.invitations))
				r.Post("/invitations", a.wrap(a.invite))
				r.Delete("/invitations/{id}", a.wrap(a.revoke))

				r.Get("/statistics/users", a.wrap(a.userStats))
				r.Get("/roles", a.wrap(a.roles))
				r.Get("/user-statuses", a.wrap(a.statuses))
			})
		})
	})

	r.NotFound(func(w http.ResponseWriter, r *http.Request) { a.fail(w, domain.Missing) })
	return r
}
