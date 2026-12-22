package routing

const (
	Identity     = "identity"
	Academic     = "academic"
	Grades       = "grades"
	Registration = "registration"
	Affairs      = "affairs"
	Notification = "notification"
)

// Routes declares the public API ownership used by the gateway.
var Routes = map[string][]string{
	Identity: {
		"GET /api/admin/accounts",
		"POST /api/admin/accounts",
		"PUT /api/admin/accounts/{id}",
		"PUT /api/admin/accounts/{id}/password",
		"DELETE /api/admin/accounts/{id}/sessions",
		"GET /api/admin/audit",
		"GET /api/admin/policies",
		"PUT /api/admin/policies",
		"GET /api/admin/security",
		"PUT /api/admin/security",
		"POST /api/auth/login", "POST /api/auth/refresh", "POST /api/auth/logout", "GET /api/auth/me", "GET /api/auth/me/profile", "PUT /api/auth/me/profile", "GET /api/auth/staff/students",
	},
	Academic: {
		"GET /api/academic/dashboard",
		"GET /api/academic/departments",
		"GET /api/academic/lecturers",
		"POST /api/academic/courses",
		"PUT /api/academic/courses/{id}",
		"POST /api/academic/classrooms",
		"PUT /api/academic/classrooms/{id}",
		"POST /api/academic/sections",
		"PUT /api/academic/sections/{id}",

		"GET /api/academic/programs", "GET /api/academic/classrooms", "GET /api/academic/courses", "GET /api/academic/terms", "GET /api/academic/lecturer/sections",
		"GET /api/academic/sections/{id}/lecturers", "POST /api/academic/sections/{id}/lecturers",
	},
	Grades: {
		"GET /api/grades/sheets/submitted",
		"PUT /api/grades/sections/{id}",
		"POST /api/grades/sections/{id}/finalize",
		"POST /api/grades/sections/{id}/return",
		"POST /api/grades/corrections",
		"GET /api/grades/me/results", "GET /api/grades/mine",
		"GET /api/grades/sections/{id}/grades", "PUT /api/grades/sections/{id}/grades", "GET /api/grades/sections/{id}/grade-history",
		"GET /api/grades/sections/{id}/sheet", "PUT /api/grades/sections/{id}/rubric", "PUT /api/grades/sections/{id}/components",
		"POST /api/grades/sections/{id}/submit", "PATCH /api/grades/sections/{id}/review",
		"POST /api/grades/sections/{id}/corrections", "GET /api/grades/me/sections/{id}/components",
		"PUT /api/grades/appeal-windows", "POST /api/grades/me/sections/{id}/appeals", "GET /api/grades/me/appeals",
		"GET /api/grades/appeals", "PATCH /api/grades/appeals/{id}",
	},
	Registration: {
		"GET /api/academic/sections", "GET /api/academic/timetable/mine", "GET /api/academic/exams/mine",
		"GET /api/registration/sections", "POST /api/registration/sections/register", "DELETE /api/registration/sections/{id}",
		"GET /api/registration/operations/{id}",
		"GET /api/registration/me/enrollments", "GET /api/registration/me/timetable", "GET /api/registration/me/exams",
		"GET /api/registration/sections/{id}/eligibility", "PUT /api/registration/windows", "GET /api/registration/windows",
		"POST /api/registration/sections/{id}/petition", "GET /api/registration/petitions/mine",
		"GET /api/registration/petitions", "PATCH /api/registration/sections/{id}/petitions/{student_id}",
		"POST /api/registration/planner/save", "GET /api/registration/planner/mine",
	},
	Affairs: {
		"GET /api/affairs/announcements/audiences",
		"GET /api/affairs/announcements", "POST /api/affairs/announcements",
		"GET /api/affairs/me/tuition", "GET /api/affairs/tuition/mine", "GET /api/affairs/staff/students/{id}/tuition", "POST /api/affairs/staff/charges",
		"POST /api/affairs/staff/payments", "GET /api/affairs/staff/payments/{id}", "PATCH /api/affairs/staff/payments/{id}",
		"GET /api/affairs/request-types", "POST /api/affairs/requests", "GET /api/affairs/requests", "GET /api/affairs/requests/mine", "GET /api/affairs/requests/queue",
		"GET /api/affairs/requests/{id}", "PUT /api/affairs/requests/{id}", "PATCH /api/affairs/requests/{id}",
		"GET /api/affairs/requests/{id}/attachments/{attachment}",
	},
	Notification: {"GET /api/notifications/mine", "GET /api/affairs/notifications/mine", "PATCH /api/affairs/notifications/{id}/read"},
}

// Public lists the routes that do not need an access token.
var Public = map[string]bool{
	"POST /api/auth/login":   true,
	"POST /api/auth/refresh": true,
}
