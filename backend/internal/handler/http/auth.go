package httpapi

import (
	"net/http"

	"hr-information-system/internal/domain"
)

func (a *API) cookie(w http.ResponseWriter, value string, age int) {
	http.SetCookie(w, &http.Cookie{
		Name:     "hris_session",
		Value:    value,
		Path:     "/api/v1",
		HttpOnly: true,
		Secure:   a.secure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   age,
	})
}

func (a *API) register(w http.ResponseWriter, r *http.Request) error {
	var v struct{ Token, Password string }
	if e := body(w, r, &v); e != nil {
		return e
	}

	if e := a.auth.Register(r.Context(), v.Token, v.Password); e != nil {
		return e
	}

	w.WriteHeader(201)
	return nil
}

func (a *API) login(w http.ResponseWriter, r *http.Request) error {
	var v struct{ Email, Password string }
	if e := body(w, r, &v); e != nil {
		return e
	}

	u, t, e := a.auth.Login(r.Context(), v.Email, v.Password)
	if e != nil {
		return e
	}

	a.cookie(w, t, int(domain.SessionLifetime.Seconds()))
	return send(w, 200, u)
}

func (a *API) me(w http.ResponseWriter, r *http.Request) error { return send(w, 200, current(r)) }

func (a *API) logout(w http.ResponseWriter, r *http.Request) error {
	c, e := r.Cookie("hris_session")
	if e != nil {
		return domain.Unauthorized
	}
	if e = a.auth.Logout(r.Context(), c.Value); e != nil {
		return e
	}

	a.cookie(w, "", -1)
	w.WriteHeader(204)
	return nil
}

func (a *API) password(w http.ResponseWriter, r *http.Request) error {
	var v struct{ CurrentPassword, NewPassword string }
	if e := body(w, r, &v); e != nil {
		return e
	}

	if e := a.auth.ChangePassword(r.Context(), current(r).ID, v.CurrentPassword, v.NewPassword); e != nil {
		return e
	}

	a.cookie(w, "", -1)
	w.WriteHeader(204)
	return nil
}

func (a *API) users(w http.ResponseWriter, r *http.Request) error {
	n, size, e := page(r)
	if e != nil {
		return e
	}

	q := r.URL.Query()
	v, total, e := a.admin.Accounts(r.Context(), current(r), q.Get("q"), q.Get("role"), q.Get("status"), size, (n-1)*size)
	if e != nil {
		return e
	}
	return send(w, 200, map[string]any{"items": v, "total": total, "page": n, "pageSize": size})
}

func (a *API) changeRole(w http.ResponseWriter, r *http.Request) error {
	i, e := id(r, "id")
	if e != nil {
		return e
	}

	var v struct{ RoleCode domain.Role }
	if e = body(w, r, &v); e != nil {
		return e
	}
	if e = a.admin.ChangeRole(r.Context(), current(r), i, v.RoleCode); e != nil {
		return e
	}

	w.WriteHeader(204)
	return nil
}

func (a *API) changeStatus(w http.ResponseWriter, r *http.Request) error {
	i, e := id(r, "id")
	if e != nil {
		return e
	}

	var v struct{ StatusCode domain.UserStatus }
	if e = body(w, r, &v); e != nil {
		return e
	}
	if e = a.admin.ChangeStatus(r.Context(), current(r), i, v.StatusCode); e != nil {
		return e
	}

	w.WriteHeader(204)
	return nil
}

func (a *API) invite(w http.ResponseWriter, r *http.Request) error {
	var v struct {
		EmployeeID int64
		Email      string
	}

	if e := body(w, r, &v); e != nil {
		return e
	}

	i, t, e := a.admin.Invite(r.Context(), current(r), v.EmployeeID, v.Email)
	if e != nil {
		return e
	}
	return send(w, 201, map[string]any{"id": i, "token": t})
}

func (a *API) invitations(w http.ResponseWriter, r *http.Request) error {
	v, e := a.admin.Invitations(r.Context(), current(r))
	if e != nil {
		return e
	}
	return send(w, 200, v)
}

func (a *API) revoke(w http.ResponseWriter, r *http.Request) error {
	i, e := id(r, "id")
	if e != nil {
		return e
	}
	if e = a.admin.RevokeInvite(r.Context(), current(r), i); e != nil {
		return e
	}

	w.WriteHeader(204)
	return nil
}

func (a *API) userStats(w http.ResponseWriter, r *http.Request) error {
	v, e := a.admin.UserStats(r.Context(), current(r))
	if e != nil {
		return e
	}
	return send(w, 200, v)
}

func (a *API) roles(w http.ResponseWriter, r *http.Request) error {
	return send(w, 200, []domain.Role{domain.RoleEmployee, domain.RoleHR, domain.RoleAdmin})
}

func (a *API) statuses(w http.ResponseWriter, r *http.Request) error {
	return send(w, 200, []domain.UserStatus{domain.UserStatusActive, domain.UserStatusBlocked})
}
