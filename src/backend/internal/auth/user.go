package auth

import "time"

type Role string

const (
	RoleStudent  Role = "student"
	RoleLecturer Role = "lecturer"
	RoleStaff    Role = "staff"
)

type User struct {
	ID int64 `json:"id,string"`
	// InstitutionalID is the MSSV of a student or the MSCB of a lecturer or
	// staff member. Users sign in with it, and it never changes (BR-18).
	InstitutionalID string    `json:"institutional_id"`
	Email           string    `json:"email"`
	FullName        string    `json:"full_name"`
	DateOfBirth     time.Time `json:"date_of_birth"`
	Role            Role      `json:"role"`
	IsActive        bool      `json:"is_active"`
	CreatedAt       time.Time `json:"created_at"`
}

// UserUpdate holds the profile fields that may change. The institutional
// identifier is not one of them (BR-18).
type UserUpdate struct {
	FullName    *string    `json:"full_name"`
	DateOfBirth *time.Time `json:"date_of_birth"`
}
