package auth

import "time"

type Role string

// The account roles of PA3 (auth.roles). A lecturer's rights on a section
// depend on their teaching assignment, not on a separate account role.
const (
	RoleStudent       Role = "STUDENT"
	RoleLecturer      Role = "LECTURER"
	RoleAcademicStaff Role = "ACADEMIC_STAFF" // Academic affairs office (PĐT / VP Đề án)
	RoleAffairsStaff  Role = "AFFAIRS_STAFF"  // Student affairs: document requests and tuition
	RoleSystemAdmin   Role = "SYSTEM_ADMIN"   // Accounts and configuration; no business data
)

// Valid reports whether r is one of the account roles.
func (r Role) Valid() bool {
	switch r {
	case RoleStudent, RoleLecturer, RoleAcademicStaff, RoleAffairsStaff, RoleSystemAdmin:
		return true
	}
	return false
}

type User struct {
	tokenVersion int64
	ID           int64  `json:"id,string"`
	PublicID     string `json:"public_id,omitempty"`
	// InstitutionalID is the MSSV of a student or the MSCB of a lecturer or
	// staff member. Users sign in with it, and it never changes (BR-18).
	InstitutionalID string    `json:"institutional_id"`
	Email           string    `json:"email"`
	FullName        string    `json:"full_name"`
	DateOfBirth     time.Time `json:"date_of_birth"`
	Role            Role      `json:"role"`
	// ProgramTrack and CohortYear are set for students only (BR-06, ADR-008).
	ProgramTrack *ProgramTrack `json:"program_track,omitempty"`
	CohortYear   *int16        `json:"cohort,omitempty"`
	IsActive     bool          `json:"is_active"`
	CreatedAt    time.Time     `json:"created_at"`
}

// UserUpdate holds the profile fields that may change. The institutional
// identifier is not one of them (BR-18).
type UserUpdate struct {
	FullName    *string    `json:"full_name"`
	DateOfBirth *time.Time `json:"date_of_birth"`
}

// ProgramTrack is the study track of a student (BR-06, ADR-008).
type ProgramTrack string

const (
	TrackStandard     ProgramTrack = "STANDARD"
	TrackProjectBased ProgramTrack = "PROJECT_BASED"
)
