package domain

type Role string

const (
	RoleEmployee Role = "employee"
	RoleHR       Role = "hr"
	RoleAdmin    Role = "admin"
)

type UserStatus string

const (
	UserStatusActive  UserStatus = "active"
	UserStatusBlocked UserStatus = "blocked"
)

type User struct {
	ID         int64      `json:"id"`
	EmployeeID int64      `json:"employeeId"`
	Email      string     `json:"email"`
	Role       Role       `json:"role"`
	Status     UserStatus `json:"status"`
}

func (u User) IsActive() bool {
	return u.Status == UserStatusActive
}

type Account struct {
	PasswordHash string `json:"-"`
	User
	Version int64 `json:"-"`
}

type Invitation struct {
	ID         int64  `json:"id"`
	EmployeeID int64  `json:"employeeId"`
	Email      string `json:"email"`
	ExpiresAt  string `json:"expiresAt"`
}

type UserStatistics struct {
	Total                          int      `json:"total"`
	Active                         int      `json:"active"`
	Blocked                        int      `json:"blocked"`
	Employee                       int      `json:"employee"`
	HR                             int      `json:"hr"`
	Admin                          int      `json:"admin"`
	MeasuredRegistrations          int      `json:"measuredRegistrations"`
	AverageRegistrationWaitSeconds *float64 `json:"averageRegistrationWaitSeconds"`
}
