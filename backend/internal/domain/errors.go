package domain

import "errors"

var (
	BadRequest   = errors.New("Требуется один JSON-объект с допустимыми полями")
	Invalid      = errors.New("Некорректные данные")
	Missing      = errors.New("Запись не найдена")
	Conflict     = errors.New("Операция противоречит текущему состоянию записи")
	Unauthorized = errors.New("Требуется действующая сессия или корректные учётные данные")
	Forbidden    = errors.New("Недостаточно прав")
)

// Problem adds a user-facing explanation to a known category of error.
type Problem struct {
	Kind    error
	Message string
}

func (p *Problem) Error() string { return p.Message }

func (p *Problem) Unwrap() error { return p.Kind }

func Explain(kind error, message string) error { return &Problem{Kind: kind, Message: message} }

var InvalidInvitation = Explain(Invalid, "Код приглашения недействителен. Проверьте код или запросите новое приглашение у администратора.")
