package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"hr-information-system/internal/domain"
)

func (a *API) employees(w http.ResponseWriter, r *http.Request) error {
	n, size, e := page(r)
	if e != nil {
		return e
	}

	q := r.URL.Query()
	f := domain.Filter{
		Query:      q.Get("q"),
		Department: q.Get("department_code"),
		Position:   q.Get("position_code"),
		Grade:      q.Get("grade_code"),
		Status:     q.Get("employment_status"),
		Sort:       q.Get("sort"),
		Order:      q.Get("order"),
		Limit:      size,
		Offset:     (n - 1) * size,
	}
	v, total, e := a.personnel.Employees(r.Context(), current(r), f)
	if e != nil {
		return e
	}
	return send(w, 200, map[string]any{"items": v, "total": total, "page": n, "pageSize": size})
}

func (a *API) employee(w http.ResponseWriter, r *http.Request) error {
	i, e := id(r, "id")
	if e != nil {
		return e
	}

	v, e := a.personnel.Employee(r.Context(), current(r), i)
	if e != nil {
		return e
	}
	return send(w, 200, v)
}

func (a *API) create(w http.ResponseWriter, r *http.Request) error {
	var v struct {
		domain.Changes
		InitialAssignment *domain.Assignment
	}

	if e := body(w, r, &v); e != nil {
		return e
	}

	card, e := a.personnel.CreateEmployee(r.Context(), current(r), v.Changes, v.InitialAssignment)
	if e != nil {
		return e
	}
	return send(w, 201, card)
}

func (a *API) patch(w http.ResponseWriter, r *http.Request) error {
	i, e := id(r, "id")
	if e != nil {
		return e
	}

	var v domain.Changes
	if e = body(w, r, &v); e != nil {
		return e
	}
	card, err := a.personnel.UpdateEmployee(r.Context(), current(r), i, v)
	if err != nil {
		return err
	}
	return send(w, http.StatusOK, card)
}

func (a *API) remove(w http.ResponseWriter, r *http.Request) error {
	i, e := id(r, "id")
	if e != nil {
		return e
	}
	if e = a.personnel.DeleteEmployee(r.Context(), current(r), i); e != nil {
		return e
	}

	w.WriteHeader(204)
	return nil
}

func (a *API) history(w http.ResponseWriter, r *http.Request) error {
	i, e := id(r, "id")
	if e != nil {
		return e
	}

	v, e := a.personnel.History(r.Context(), current(r), i)
	if e != nil {
		return e
	}
	return send(w, 200, v)
}

func (a *API) saveAssignment(w http.ResponseWriter, r *http.Request, previous int64, v domain.Assignment) error {
	i, e := id(r, "id")
	if e != nil {
		return e
	}
	assignment, err := a.personnel.Assign(r.Context(), current(r), i, previous, v)
	if err != nil {
		return err
	}
	return send(w, http.StatusCreated, assignment)
}

func (a *API) assign(w http.ResponseWriter, r *http.Request) error {
	var v domain.Assignment
	if e := body(w, r, &v); e != nil {
		return e
	}
	return a.saveAssignment(w, r, 0, v)
}

func (a *API) transfer(w http.ResponseWriter, r *http.Request) error {
	var v struct {
		PreviousAssignmentID                                           int64
		EffectiveDate, DepartmentCode, PositionCode, GradeCode, Salary string
	}

	if e := body(w, r, &v); e != nil {
		return e
	}
	if v.PreviousAssignmentID <= 0 {
		return domain.Invalid
	}
	return a.saveAssignment(w, r, v.PreviousAssignmentID, domain.Assignment{
		Start:      v.EffectiveDate,
		Department: v.DepartmentCode,
		Position:   v.PositionCode,
		Grade:      v.GradeCode,
		Salary:     v.Salary,
	})
}

func (a *API) terminate(w http.ResponseWriter, r *http.Request) error {
	i, e := id(r, "id")
	if e != nil {
		return e
	}

	var v struct {
		AssignmentID   int64
		LastWorkingDay string
	}
	if e = body(w, r, &v); e != nil {
		return e
	}
	if e = a.personnel.Terminate(r.Context(), current(r), i, v.AssignmentID, v.LastWorkingDay); e != nil {
		return e
	}

	w.WriteHeader(204)
	return nil
}

func (a *API) document(w http.ResponseWriter, r *http.Request) error {
	i, e := id(r, "id")
	if e != nil {
		return e
	}

	kind := chi.URLParam(r, "kind")
	switch r.Method {
	case http.MethodGet:
		v, e := a.personnel.Document(r.Context(), current(r), i, kind)
		if e != nil {
			return e
		}
		return send(w, 200, v)
	case http.MethodPut:
		var v domain.Document
		if e = body(w, r, &v); e != nil {
			return e
		}
		if e = a.personnel.SaveDocument(r.Context(), current(r), i, kind, v); e != nil {
			return e
		}
		return send(w, 200, v)
	default:
		if e = a.personnel.DeleteDocument(r.Context(), current(r), i, kind); e != nil {
			return e
		}

		w.WriteHeader(204)
		return nil
	}
}

func (a *API) directory(w http.ResponseWriter, r *http.Request) error {
	dir, code := chi.URLParam(r, "dir"), chi.URLParam(r, "code")
	switch r.Method {
	case http.MethodGet:
		v, e := a.personnel.Directory(r.Context(), dir)
		if e != nil {
			return e
		}
		return send(w, 200, v)
	case http.MethodDelete:
		if e := a.personnel.DeleteEntry(r.Context(), current(r), dir, code); e != nil {
			return e
		}

		w.WriteHeader(204)
		return nil
	default:
		var v domain.DirectoryEntry
		if e := body(w, r, &v); e != nil {
			return e
		}

		create := r.Method == http.MethodPost
		if !create {
			if v.Code != "" && v.Code != code {
				return domain.Invalid
			}
			v.Code = code
		}
		if e := a.personnel.SaveEntry(r.Context(), current(r), dir, v, create); e != nil {
			return e
		}

		status := 200
		if create {
			status = 201
		}
		return send(w, status, v)
	}
}

func (a *API) stats(w http.ResponseWriter, r *http.Request) error {
	date := r.URL.Query().Get("as_of")
	report, err := a.personnel.Headcount(r.Context(), current(r), date)
	if err != nil {
		return err
	}
	return send(w, http.StatusOK, report)
}
