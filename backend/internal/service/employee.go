package service

import (
	"context"
	"regexp"
	"strings"
	"time"

	"hr-information-system/internal/domain"
)

type Personnel struct{ records PersonnelRepository }

func NewPersonnel(records PersonnelRepository) *Personnel { return &Personnel{records: records} }

func canReadCard(actor domain.User, id int64) bool {
	return actor.Role == domain.RoleHR || (id > 0 && actor.EmployeeID == id)
}

const earliestPersonnelDate = "2010-01-01"

func dateInRange(s, earliest string, latest time.Time) bool {
	_, err := time.Parse(time.DateOnly, s)
	return err == nil && s >= earliest && s <= latest.UTC().Format(time.DateOnly)
}

func pastOrToday(s string) bool { return dateInRange(s, earliestPersonnelDate, time.Now()) }

// Clamp February 29 to the last day of February in the target year.
func yearsBefore(day time.Time, years int) time.Time {
	day = day.UTC()
	year := day.Year() - years
	last := time.Date(year, day.Month()+1, 0, 0, 0, 0, 0, time.UTC)
	return time.Date(year, day.Month(), min(day.Day(), last.Day()), 0, 0, 0, 0, time.UTC)
}

func validateBirthDate(value *string, now time.Time) error {
	oldest := yearsBefore(now, 101).AddDate(0, 0, 1)
	if value != nil && !dateInRange(*value, oldest.Format(time.DateOnly), yearsBefore(now, 16)) {
		return domain.Explain(domain.Invalid, "Возраст сотрудника должен быть от 16 до 100 полных лет.")
	}
	return nil
}

// Accept a Russian national number with an international or domestic prefix.
var russianPhone = regexp.MustCompile(`^(\+7|8)[ -]?(\([2-589][0-9]{2}\)|[2-589][0-9]{2})[ -]?[0-9]{3}[ -]?[0-9]{2}[ -]?[0-9]{2}$`)
var phoneSeparators = strings.NewReplacer(" ", "", "-", "", "(", "", ")", "")

func validateCard(v domain.Changes, create bool) error {
	if create && (v.FirstName == nil || v.LastName == nil) {
		return domain.Explain(domain.Invalid, "Укажите имя и фамилию сотрудника.")
	}

	for _, s := range []*string{v.FirstName, v.LastName} {
		if s != nil {
			*s = strings.TrimSpace(*s)
			if *s == "" {
				return domain.Explain(domain.Invalid, "Укажите имя и фамилию сотрудника.")
			}
		}
	}
	if v.Sex != nil {
		switch strings.ToLower(strings.TrimSpace(*v.Sex)) {
		case "мужской":
			*v.Sex = "Мужской"
		case "женский":
			*v.Sex = "Женский"
		case "":
			*v.Sex = ""
		default:
			return domain.Explain(domain.Invalid, "Выберите пол: мужской или женский.")
		}
	}
	if v.Phone != nil && *v.Phone != "" {
		if !russianPhone.MatchString(*v.Phone) {
			return domain.Explain(domain.Invalid, "Введите российский номер, например +7 (912) 345-67-89 или 8 495 123-45-67.")
		}
		digits := phoneSeparators.Replace(*v.Phone)
		*v.Phone = "+7" + digits[len(digits)-10:]
	}
	return validateBirthDate(v.BirthDate, time.Now())
}

var amount = regexp.MustCompile(`^[0-9]{1,13}(\.[0-9]{1,2})?$`)

func validateAssignment(v domain.Assignment) error {
	if !pastOrToday(v.Start) {
		return domain.Explain(domain.Invalid, "Дата начала назначения должна быть корректной и с 01.01.2010 по сегодняшний день включительно.")
	}
	if !amount.MatchString(v.Salary) {
		return domain.Explain(domain.Invalid, "Введите неотрицательный оклад: до 13 цифр до точки и до двух после.")
	}
	if v.Department == "" || v.Position == "" || v.Grade == "" {
		return domain.Explain(domain.Invalid, "Выберите подразделение, должность и грейд.")
	}
	if v.End != nil || v.ID != 0 || v.EmployeeID != 0 {
		return domain.Invalid
	}
	return nil
}

func (a *Personnel) CreateEmployee(c context.Context, actor domain.User, v domain.Changes, first *domain.Assignment) (domain.Card, error) {
	if actor.Role != domain.RoleHR {
		return domain.Card{}, domain.Forbidden
	}
	if err := validateCard(v, true); err != nil {
		return domain.Card{}, err
	}
	if first != nil {
		if err := validateAssignment(*first); err != nil {
			return domain.Card{}, err
		}
	}

	id, err := a.records.CreateEmployee(c, v, first)
	if err != nil {
		return domain.Card{}, err
	}
	return a.records.Employee(c, id)
}

func (s *Personnel) Employees(ctx context.Context, actor domain.User, filter domain.Filter) ([]domain.Card, int, error) {
	if actor.Role != domain.RoleHR {
		return nil, 0, domain.Forbidden
	}
	if filter.Sort == "" {
		filter.Sort = "last_name"
	}
	if filter.Order == "" {
		filter.Order = "asc"
	}
	switch filter.Status {
	case "", "active", "former", "unassigned":
	default:
		return nil, 0, domain.Invalid
	}
	return s.records.Employees(ctx, filter)
}

func (s *Personnel) Employee(ctx context.Context, actor domain.User, id int64) (domain.Card, error) {
	if !canReadCard(actor, id) {
		return domain.Card{}, domain.Forbidden
	}
	return s.records.Employee(ctx, id)
}

func (s *Personnel) UpdateEmployee(ctx context.Context, actor domain.User, id int64, changes domain.Changes) (domain.Card, error) {
	if !canReadCard(actor, id) {
		return domain.Card{}, domain.Forbidden
	}
	if actor.Role != domain.RoleHR && (changes.FirstName != nil || changes.LastName != nil || changes.MiddleName != nil || changes.Sex != nil || changes.BirthDate != nil) {
		return domain.Card{}, domain.Forbidden
	}
	if err := validateCard(changes, false); err != nil {
		return domain.Card{}, err
	}
	if err := s.records.UpdateEmployee(ctx, id, changes); err != nil {
		return domain.Card{}, err
	}
	return s.records.Employee(ctx, id)
}

func (s *Personnel) DeleteEmployee(ctx context.Context, actor domain.User, id int64) error {
	if actor.Role != domain.RoleHR {
		return domain.Forbidden
	}
	return s.records.DeleteEmployee(ctx, id)
}

func (s *Personnel) History(ctx context.Context, actor domain.User, id int64) ([]domain.Assignment, error) {
	if !canReadCard(actor, id) {
		return nil, domain.Forbidden
	}
	return s.records.History(ctx, id)
}

func (s *Personnel) Assign(ctx context.Context, actor domain.User, id, previous int64, assignment domain.Assignment) (domain.Assignment, error) {
	if actor.Role != domain.RoleHR {
		return domain.Assignment{}, domain.Forbidden
	}
	if err := validateAssignment(assignment); err != nil {
		return domain.Assignment{}, err
	}
	key, err := s.records.Assign(ctx, id, previous, assignment)
	if err != nil {
		return domain.Assignment{}, err
	}
	assignment.ID = key
	assignment.EmployeeID = id
	return assignment, nil
}

func (s *Personnel) Terminate(ctx context.Context, actor domain.User, id, assignment int64, last string) error {
	if actor.Role != domain.RoleHR {
		return domain.Forbidden
	}
	if assignment <= 0 {
		return domain.Invalid
	}
	today := time.Now().UTC()
	if !dateInRange(last, today.Format(time.DateOnly), today.AddDate(0, 0, 14)) {
		return domain.Explain(domain.Invalid, "Последний рабочий день должен быть в пределах 14 календарных дней с даты оформления увольнения, включая обе границы.")
	}
	return s.records.Terminate(ctx, id, assignment, last)
}

func (s *Personnel) Headcount(ctx context.Context, actor domain.User, date string) (domain.Headcount, error) {
	if actor.Role != domain.RoleHR {
		return domain.Headcount{}, domain.Forbidden
	}
	if date == "" {
		date = time.Now().UTC().Format(time.DateOnly)
	}
	if !dateInRange(date, earliestPersonnelDate, time.Now().UTC().AddDate(2, 0, 0)) {
		return domain.Headcount{}, domain.Explain(domain.Invalid, "Выберите дату с 01.01.2010 и не более чем на два года вперёд.")
	}
	counts, err := s.records.Stats(ctx, date)
	if err != nil {
		return domain.Headcount{}, err
	}
	result := domain.Headcount{AsOf: date, Departments: counts}
	for _, v := range counts {
		result.Total += v.Count
	}
	return result, nil
}
