package domain

type Employee struct {
	ID         int64   `json:"id"`
	LastName   string  `json:"lastName"`
	FirstName  string  `json:"firstName"`
	MiddleName string  `json:"middleName"`
	Sex        string  `json:"sex"`
	BirthDate  *string `json:"birthDate"`
	Phone      string  `json:"phone"`
	About      string  `json:"about"`
}
