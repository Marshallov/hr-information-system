package domain

// В PATCH nil сохраняет прежнее значение поля, а указатель на пустую строку передаёт очистку текстового поля.
type Changes struct {
	FirstName  *string `json:"firstName"`
	LastName   *string `json:"lastName"`
	MiddleName *string `json:"middleName"`
	Sex        *string `json:"sex"`
	BirthDate  *string `json:"birthDate"`
	Phone      *string `json:"phone"`
	About      *string `json:"about"`
}

// Период назначения включает Start и исключает End. Открытый период имеет End == nil.
type Assignment struct {
	ID         int64   `json:"id,omitempty"`
	EmployeeID int64   `json:"employeeId,omitempty"`
	Department string  `json:"departmentCode"`
	Position   string  `json:"positionCode"`
	Grade      string  `json:"gradeCode"`
	Salary     string  `json:"salary"`
	Start      string  `json:"startDate"`
	End        *string `json:"endDate,omitempty"`
}

type Card struct {
	Employee
	Current *Assignment `json:"currentAssignment"`
}

type DirectoryEntry struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type Document struct {
	Number   string  `json:"number"`
	Series   string  `json:"series,omitempty"`
	IssuedBy string  `json:"issuedBy,omitempty"`
	IssuedOn *string `json:"issuedOn,omitempty"`
}

type Filter struct {
	Query, Department, Position, Grade, Status, Sort, Order string
	Limit, Offset                                           int
}

type Count struct {
	Code  string `json:"code"`
	Count int    `json:"count"`
}

type Headcount struct {
	AsOf        string  `json:"asOf"`
	Total       int     `json:"total"`
	Departments []Count `json:"departments"`
}
