package app

import (
	"context"
	"net/http"
	"net/netip"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/academics"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/announcement"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/auth"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/documents"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/notification"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/authn"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/events"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/server"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/routing"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/tuition"
)

// NewHandler wires the legacy single-process entry point.
func NewHandler(pool *pgxpool.Pool, trustedProxies []netip.Prefix, signer *authn.Signer, pingRedis func(context.Context) error) (http.Handler, error) {
	identity, err := auth.NewHandler(auth.NewService(auth.NewStore(pool)), signer)
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	checks := []func(context.Context) error{pool.Ping}
	if pingRedis != nil {
		checks = append(checks, pingRedis)
	}
	server.HealthRoutes(mux, checks...)
	routes := serviceRoutes{mux, identity.RequireLogin}
	routes.mountIdentity(identity)
	academic := academics.NewHandler(academics.NewService(academics.NewStore(pool)))
	routes.mountAcademic(academic)
	routes.mountGrades(academic)
	routes.mountRegistration(academic)
	routes.mountAffairs(pool)
	return auth.TrustClientIP(trustedProxies, requestTrace(mux)), nil
}

// NewDomainHandler wires one split service. registration is the registration
// service with its seat engine; when nil, registrations commit synchronously.
func NewDomainHandler(service string, pool *pgxpool.Pool, verifier *authn.Verifier, registration *academics.Service,
	checks ...func(context.Context) error) http.Handler {
	mux := http.NewServeMux()
	server.HealthRoutes(mux, append([]func(context.Context) error{pool.Ping}, checks...)...)
	routes := serviceRoutes{mux, auth.Enforce(pool, service, auth.RequireAccessToken(verifier))}
	switch service {
	case routing.Academic:
		routes.protected("GET /api/academic/dashboard", dashboard, auth.RoleStudent)
		routes.mountAcademic(academics.NewHandler(academics.NewService(academics.NewStore(pool))))
	case routing.Grades:
		routes.mountGrades(academics.NewHandler(academics.NewService(academics.NewStore(pool))))
	case routing.Registration:
		if registration == nil {
			registration = academics.NewService(academics.NewRegistrationStore(pool))
		}
		routes.mountRegistration(academics.NewHandler(registration))
	case routing.Affairs:
		routes.mountAffairs(pool)
	case routing.Notification:
		routes.protected("GET /api/notifications/mine", notification.Handler(pool))
		routes.protected("GET /api/affairs/notifications/mine", notification.Handler(pool))
		routes.protected("PATCH /api/affairs/notifications/{id}/read", notification.MarkRead(pool))
	}
	return requestTrace(mux)
}

type serviceRoutes struct {
	mux   *http.ServeMux
	login func(http.Handler) http.Handler
}

func (r serviceRoutes) protected(pattern string, handler http.HandlerFunc, role ...auth.Role) {
	var endpoint http.Handler = handler
	if len(role) > 0 {
		endpoint = auth.RequireRole(role...)(endpoint)
	}
	r.mux.Handle(pattern, r.login(endpoint))
}

func (r serviceRoutes) mountIdentity(h *auth.Handler) {
	r.mux.HandleFunc("POST /api/auth/login", h.Login)
	r.mux.HandleFunc("POST /api/auth/refresh", h.Refresh)
	r.protected("POST /api/auth/logout", h.Logout)
	r.protected("GET /api/auth/me", h.Me)
	r.protected("GET /api/auth/me/profile", h.Profile)
	r.protected("PUT /api/auth/me/profile", h.Profile)
	r.protected("GET /api/auth/staff/students", h.ListStudents, auth.RoleAcademicStaff, auth.RoleAffairsStaff)
}

func (r serviceRoutes) mountAcademic(h *academics.Handler) {
	r.protected("GET /api/academic/departments", h.Departments, auth.RoleStudent, auth.RoleLecturer, auth.RoleAcademicStaff)
	r.protected("POST /api/academic/courses", h.SaveCourse, auth.RoleAcademicStaff)
	r.protected("PUT /api/academic/courses/{id}", h.SaveCourse, auth.RoleAcademicStaff)
	r.protected("POST /api/academic/classrooms", h.SaveClassroom, auth.RoleAcademicStaff)
	r.protected("PUT /api/academic/classrooms/{id}", h.SaveClassroom, auth.RoleAcademicStaff)
	r.protected("POST /api/academic/sections", h.SaveSection, auth.RoleAcademicStaff)
	r.protected("PUT /api/academic/sections/{id}", h.SaveSection, auth.RoleAcademicStaff)

	r.protected("GET /api/academic/programs", h.Programs, auth.RoleStudent, auth.RoleLecturer, auth.RoleAcademicStaff)
	r.protected("GET /api/academic/classrooms", h.Classrooms, auth.RoleStudent, auth.RoleLecturer, auth.RoleAcademicStaff)
	r.protected("GET /api/academic/courses", h.Courses, auth.RoleStudent, auth.RoleLecturer, auth.RoleAcademicStaff)
	r.protected("GET /api/academic/terms", h.ListTerms)
	r.protected("GET /api/academic/lecturers", h.Lecturers, auth.RoleAcademicStaff)
	r.protected("GET /api/academic/lecturer/sections", h.LecturerSections, auth.RoleLecturer)
	r.protected("GET /api/academic/sections/{id}/lecturers", h.SectionLecturers, auth.RoleAcademicStaff, auth.RoleLecturer)
	r.protected("POST /api/academic/sections/{id}/lecturers", h.AssignLecturers, auth.RoleAcademicStaff)
}

func (r serviceRoutes) mountGrades(h *academics.Handler) {
	r.protected("GET /api/grades/sheets/submitted", h.SubmittedSheets, auth.RoleAcademicStaff)
	r.protected("PUT /api/grades/sections/{id}", h.SaveComponentScores, auth.RoleLecturer)
	r.protected("POST /api/grades/sections/{id}/finalize", h.FinalizeGradeSheet, auth.RoleAcademicStaff)
	r.protected("POST /api/grades/sections/{id}/return", h.ReturnGradeSheet, auth.RoleAcademicStaff)
	r.protected("POST /api/grades/corrections", h.CorrectGrade, auth.RoleAcademicStaff)
	r.protected("GET /api/grades/me/results", h.Results, auth.RoleStudent)
	r.protected("GET /api/grades/mine", h.Results, auth.RoleStudent)
	r.protected("GET /api/grades/sections/{id}/grades", h.Roster, auth.RoleLecturer)
	r.protected("PUT /api/grades/sections/{id}/grades", h.SaveGrades, auth.RoleLecturer)
	r.protected("GET /api/grades/sections/{id}/grade-history", h.GradeHistory, auth.RoleLecturer)
	r.protected("GET /api/grades/sections/{id}/sheet", h.GradeSheet, auth.RoleLecturer, auth.RoleAcademicStaff)
	r.protected("PUT /api/grades/sections/{id}/rubric", h.SetGradeRubric, auth.RoleAcademicStaff)
	r.protected("PUT /api/grades/sections/{id}/components", h.SaveComponentScores, auth.RoleLecturer)
	r.protected("POST /api/grades/sections/{id}/submit", h.SubmitGradeSheet, auth.RoleLecturer)
	r.protected("PATCH /api/grades/sections/{id}/review", h.ReviewGradeSheet, auth.RoleAcademicStaff)
	r.protected("POST /api/grades/sections/{id}/corrections", h.CorrectGrade, auth.RoleAcademicStaff)
	r.protected("GET /api/grades/me/sections/{id}/components", h.FinalizedComponents, auth.RoleStudent)
	r.protected("PUT /api/grades/appeal-windows", h.SetAppealWindow, auth.RoleAcademicStaff)
	r.protected("POST /api/grades/me/sections/{id}/appeals", h.SubmitGradeAppeal, auth.RoleStudent)
	r.protected("GET /api/grades/me/appeals", h.GradeAppeals, auth.RoleStudent)
	r.protected("GET /api/grades/appeals", h.GradeAppeals, auth.RoleAcademicStaff)
	r.protected("PATCH /api/grades/appeals/{id}", h.ReviewGradeAppeal, auth.RoleAcademicStaff)
}

func (r serviceRoutes) mountRegistration(h *academics.Handler) {
	r.protected("GET /api/academic/sections", h.ListSections)
	r.protected("GET /api/academic/timetable/mine", h.Timetable, auth.RoleStudent)
	r.protected("GET /api/academic/exams/mine", h.Exams, auth.RoleStudent)
	r.protected("GET /api/registration/sections", h.ListSections)
	r.protected("POST /api/registration/sections/register", h.Register, auth.RoleStudent)
	r.protected("DELETE /api/registration/sections/{id}", h.Drop, auth.RoleStudent)
	r.protected("GET /api/registration/operations/{id}", h.Operation, auth.RoleStudent)
	r.protected("GET /api/registration/me/enrollments", h.Enrollments, auth.RoleStudent)
	r.protected("GET /api/registration/me/timetable", h.Timetable, auth.RoleStudent)
	r.protected("GET /api/registration/me/exams", h.Exams, auth.RoleStudent)
	r.protected("GET /api/registration/sections/{id}/eligibility", h.PreviewRegistration, auth.RoleStudent)
	r.protected("GET /api/registration/windows", h.RegistrationWindows, auth.RoleAcademicStaff, auth.RoleStudent)
	r.protected("PUT /api/registration/windows", h.SetRegistrationWindow, auth.RoleAcademicStaff)
	r.protected("POST /api/registration/sections/{id}/petition", h.SubmitPetition, auth.RoleStudent)
	r.protected("GET /api/registration/petitions/mine", h.ListPetitions, auth.RoleStudent)
	r.protected("GET /api/registration/petitions", h.ListPetitions, auth.RoleAcademicStaff)
	r.protected("PATCH /api/registration/sections/{id}/petitions/{student_id}", h.ReviewPetition, auth.RoleAcademicStaff)
	r.protected("POST /api/registration/planner/save", h.SavePlannerDraft, auth.RoleStudent)
	r.protected("GET /api/registration/planner/mine", h.PlannerDrafts, auth.RoleStudent)
}

func (r serviceRoutes) mountAffairs(pool *pgxpool.Pool) {
	board := announcement.Handler{Pool: pool}
	r.protected("GET /api/affairs/announcements/audiences", board.Audiences, auth.RoleAffairsStaff)
	r.protected("GET /api/affairs/announcements", board.Feed)
	r.protected("POST /api/affairs/announcements", board.Publish, auth.RoleAffairsStaff)
	fees := tuition.NewHandler(tuition.NewService(tuition.NewStore(pool)))
	r.protected("GET /api/affairs/me/tuition", fees.Summary, auth.RoleStudent)
	r.protected("GET /api/affairs/tuition/mine", fees.Summary, auth.RoleStudent)
	r.protected("GET /api/affairs/staff/students/{id}/tuition", fees.StudentSummary, auth.RoleAffairsStaff)
	r.protected("POST /api/affairs/staff/charges", fees.AddCharge, auth.RoleAffairsStaff)
	r.protected("POST /api/affairs/staff/payments", fees.RecordPayment, auth.RoleAffairsStaff)
	r.protected("GET /api/affairs/staff/payments/{id}", fees.Payment, auth.RoleAffairsStaff)
	r.protected("PATCH /api/affairs/staff/payments/{id}", fees.UpdatePayment, auth.RoleAffairsStaff)

	docs := documents.NewHandler(documents.NewService(documents.NewStore(pool)))
	r.protected("GET /api/affairs/request-types", docs.Types, auth.RoleStudent, auth.RoleAffairsStaff)
	r.protected("POST /api/affairs/requests", docs.Submit, auth.RoleStudent)
	r.protected("GET /api/affairs/requests", docs.List, auth.RoleAffairsStaff)
	r.protected("GET /api/affairs/requests/mine", docs.Mine, auth.RoleStudent)
	r.protected("GET /api/affairs/requests/queue", docs.Queue, auth.RoleAffairsStaff)
	r.protected("GET /api/affairs/requests/{id}", docs.Get)
	r.protected("PUT /api/affairs/requests/{id}", docs.Revise, auth.RoleStudent)
	r.protected("PATCH /api/affairs/requests/{id}", docs.Review, auth.RoleAffairsStaff)
	r.protected("GET /api/affairs/requests/{id}/attachments/{attachment}", docs.Attachment, auth.RoleStudent, auth.RoleAffairsStaff)
}

func requestTrace(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := events.WithTraceID(r.Context(), r.Header.Get("X-Request-ID"))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
