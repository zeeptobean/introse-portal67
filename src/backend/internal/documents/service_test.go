package documents

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/auth"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/authn/authntest"
)

func TestDocumentModelHelpers(t *testing.T) {
	if len(RequestTypes) != 14 {
		t.Fatalf("len(RequestTypes) = %d, want the 14 PA3 types", len(RequestTypes))
	}
	for _, rt := range []RequestType{TypeEnrollmentVerification, TypeOfficialTranscript, TypeMilitaryPostponement, TypeTuitionExtension, TypeOther} {
		if !rt.valid() {
			t.Errorf("%q.valid() = false, want true", rt)
		}
	}
	for _, rt := range []RequestType{"", "INVALID_TYPE", "transcript", "official_transcript"} {
		if rt.valid() {
			t.Errorf("%q.valid() = true, want false", rt)
		}
	}

	for _, st := range []Status{StatusSubmitted, StatusUnderReview, StatusRequiresInformation, StatusApproved, StatusRejected, StatusCompleted} {
		if !st.valid() {
			t.Errorf("%q.valid() = false, want true", st)
		}
	}
	for _, st := range []Status{"", "pending", "approved", "CANCELLED"} {
		if st.valid() {
			t.Errorf("%q.valid() = true, want false", st)
		}
	}

	if got := (&ValidationError{Message: "invalid input"}).Error(); got != "invalid input" {
		t.Errorf("ValidationError.Error() = %q, want %q", got, "invalid input")
	}
}

func TestStaffTransitionsFollowSM03(t *testing.T) {
	allowed := map[[2]Status]bool{
		{StatusSubmitted, StatusUnderReview}:           true,
		{StatusUnderReview, StatusRequiresInformation}: true,
		{StatusUnderReview, StatusApproved}:            true,
		{StatusUnderReview, StatusRejected}:            true,
		{StatusApproved, StatusCompleted}:              true,
	}
	all := []Status{StatusSubmitted, StatusUnderReview, StatusRequiresInformation, StatusApproved, StatusRejected, StatusCompleted}
	for _, from := range all {
		for _, to := range all {
			got := false
			for _, next := range staffTransitions[from] {
				got = got || next == to
			}
			if got != allowed[[2]Status{from, to}] {
				t.Errorf("staff %s -> %s allowed = %v, want %v", from, to, got, !got)
			}
		}
	}
	for _, s := range []Status{StatusRequiresInformation, StatusApproved, StatusRejected} {
		if !needsReason(s) {
			t.Errorf("needsReason(%s) = false, want true", s)
		}
	}
	for _, s := range []Status{StatusSubmitted, StatusUnderReview, StatusCompleted} {
		if needsReason(s) {
			t.Errorf("needsReason(%s) = true, want false", s)
		}
	}
}

func TestSubmitValidation(t *testing.T) {
	svc := NewService(nil)
	student := auth.User{ID: 1, Role: auth.RoleStudent}

	tests := []struct {
		name  string
		input SubmitInput
	}{
		{"invalid request type", SubmitInput{RequestType: RequestType("INVALID_TYPE"), Purpose: "Scholarship"}},
		{"empty request type", SubmitInput{RequestType: RequestType(""), Purpose: "Scholarship"}},
		{"empty purpose", SubmitInput{RequestType: TypeOfficialTranscript, Purpose: ""}},
		{"whitespace purpose", SubmitInput{RequestType: TypeEnrollmentVerification, Purpose: " \t\n  "}},
		{"purpose exceeds 1000 unicode runes", SubmitInput{RequestType: TypeOther, Purpose: strings.Repeat("á", maxTextLength+1)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Submit(t.Context(), student, tt.input)
			var vErr *ValidationError
			if !errors.As(err, &vErr) {
				t.Fatalf("Submit() error = %v, want *ValidationError", err)
			}
		})
	}
	if _, err := svc.Submit(t.Context(), auth.User{ID: 5, Role: auth.RoleAffairsStaff},
		SubmitInput{RequestType: TypeOther, Purpose: "x"}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("staff Submit() error = %v, want ErrForbidden", err)
	}

	// Exactly 1000 multi-byte runes (2000 bytes) must be accepted by rune validation.
	if err := validateText("purpose", strings.Repeat("á", maxTextLength)); err != nil {
		t.Fatalf("validateText(1000 multi-byte runes) = %v, want nil", err)
	}
}

func TestListsCheckTheRole(t *testing.T) {
	svc := NewService(nil)
	student := auth.User{ID: 1, Role: auth.RoleStudent}
	staff := auth.User{ID: 5, Role: auth.RoleAffairsStaff}
	lecturer := auth.User{ID: 3, Role: auth.RoleLecturer}

	badStatus := Status("cancelled")
	if _, err := svc.List(t.Context(), staff, &badStatus); !errors.As(err, new(*ValidationError)) {
		t.Fatalf("List(invalid status) error = %v, want *ValidationError", err)
	}
	for _, viewer := range []auth.User{student, lecturer} {
		if _, err := svc.List(t.Context(), viewer, nil); !errors.Is(err, ErrForbidden) {
			t.Errorf("List(role=%s) error = %v, want ErrForbidden", viewer.Role, err)
		}
		if _, err := svc.Queue(t.Context(), viewer); !errors.Is(err, ErrForbidden) {
			t.Errorf("Queue(role=%s) error = %v, want ErrForbidden", viewer.Role, err)
		}
	}
	for _, viewer := range []auth.User{staff, lecturer} {
		if _, err := svc.Mine(t.Context(), viewer); !errors.Is(err, ErrForbidden) {
			t.Errorf("Mine(role=%s) error = %v, want ErrForbidden", viewer.Role, err)
		}
	}
}

func TestGetAccess(t *testing.T) {
	svc := NewService(nil)
	for _, viewer := range []auth.User{
		{ID: 3, Role: auth.RoleLecturer},
		{ID: 6, Role: auth.RoleAcademicStaff},
		{ID: 7, Role: auth.RoleSystemAdmin},
		{ID: 9, Role: auth.Role("")},
	} {
		if _, err := svc.Get(t.Context(), viewer, 1); !errors.Is(err, ErrForbidden) {
			t.Fatalf("Get(role=%q) error = %v, want ErrForbidden", viewer.Role, err)
		}
	}
}

func TestReviewValidationAndAccess(t *testing.T) {
	svc := NewService(nil)
	validInput := ReviewInput{Status: StatusApproved, Version: 2, Reason: "Verified and ready for pickup."}

	for _, actor := range []auth.User{
		{ID: 1, Role: auth.RoleStudent},
		{ID: 3, Role: auth.RoleLecturer},
		{ID: 9, Role: auth.Role("")},
	} {
		t.Run("forbidden/"+string(actor.Role), func(t *testing.T) {
			if _, err := svc.Review(t.Context(), actor, 1, validInput); !errors.Is(err, ErrForbidden) {
				t.Fatalf("Review(role=%q) error = %v, want ErrForbidden", actor.Role, err)
			}
		})
	}

	staff := auth.User{ID: 5, Role: auth.RoleAffairsStaff}
	tests := []struct {
		name  string
		input ReviewInput
	}{
		{"old status name", ReviewInput{Status: Status("approved"), Version: 2, Reason: "ok"}},
		{"empty status", ReviewInput{Status: Status(""), Version: 2, Reason: "ok"}},
		{"missing version", ReviewInput{Status: StatusApproved, Reason: "ok"}},
		{"empty reason", ReviewInput{Status: StatusApproved, Version: 2, Reason: ""}},
		{"whitespace reason", ReviewInput{Status: StatusRejected, Version: 2, Reason: " \t\n "}},
		{"question without reason", ReviewInput{Status: StatusRequiresInformation, Version: 2}},
		{"reason exceeds 1000 unicode runes", ReviewInput{Status: StatusApproved, Version: 2, Reason: strings.Repeat("ệ", maxTextLength+1)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Review(t.Context(), staff, 1, tt.input)
			var vErr *ValidationError
			if !errors.As(err, &vErr) {
				t.Fatalf("Review() error = %v, want *ValidationError", err)
			}
		})
	}
}

func TestReviseValidationAndAccess(t *testing.T) {
	svc := NewService(nil)
	if _, err := svc.Revise(t.Context(), auth.User{ID: 5, Role: auth.RoleAffairsStaff}, 1,
		ReviseInput{Purpose: "More detail", Version: 3}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("staff Revise() error = %v, want ErrForbidden", err)
	}
	student := auth.User{ID: 1, Role: auth.RoleStudent}
	for _, in := range []ReviseInput{{Purpose: " ", Version: 3}, {Purpose: "More detail"}} {
		if _, err := svc.Revise(t.Context(), student, 1, in); !errors.As(err, new(*ValidationError)) {
			t.Errorf("Revise(%+v) error = %v, want *ValidationError", in, err)
		}
	}
}

func TestDocumentHandlerValidationAndErrorMapping(t *testing.T) {
	signer, verifier := authntest.Keys(t)
	h := NewHandler(NewService(nil))

	serveAs := func(role auth.Role, userID int64, fn http.HandlerFunc, r *http.Request) *httptest.ResponseRecorder {
		r.Header.Set("Authorization", authntest.Bearer(t, signer, userID, string(role)))
		w := httptest.NewRecorder()
		auth.RequireAccessToken(verifier)(fn).ServeHTTP(w, r)
		return w
	}

	t.Run("Submit bad JSON and validation error", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodPost, "/api/affairs/requests", bytes.NewBufferString("{bad"))
		if w := serveAs(auth.RoleStudent, 1, h.Submit, r); w.Code != http.StatusBadRequest {
			t.Fatalf("Submit bad JSON status = %d, want 400", w.Code)
		}
		r = httptest.NewRequest(http.MethodPost, "/api/affairs/requests", bytes.NewBufferString(`{"request_type_code":"INVALID_TYPE","purpose":"ok"}`))
		if w := serveAs(auth.RoleStudent, 1, h.Submit, r); w.Code != http.StatusBadRequest {
			t.Fatalf("Submit validation status = %d, want 400", w.Code)
		}
	})

	t.Run("List invalid status and forbidden roles", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodGet, "/api/affairs/requests?status=bad", nil)
		if w := serveAs(auth.RoleAffairsStaff, 5, h.List, r); w.Code != http.StatusBadRequest {
			t.Fatalf("List invalid status = %d, want 400", w.Code)
		}
		r = httptest.NewRequest(http.MethodGet, "/api/affairs/requests/queue", nil)
		if w := serveAs(auth.RoleStudent, 1, h.Queue, r); w.Code != http.StatusForbidden {
			t.Fatalf("Queue student status = %d, want 403", w.Code)
		}
		r = httptest.NewRequest(http.MethodGet, "/api/affairs/requests/mine", nil)
		if w := serveAs(auth.RoleLecturer, 3, h.Mine, r); w.Code != http.StatusForbidden {
			t.Fatalf("Mine lecturer status = %d, want 403", w.Code)
		}
	})

	t.Run("Get invalid ID and forbidden lecturer", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodGet, "/api/affairs/requests/abc", nil)
		r.SetPathValue("id", "abc")
		if w := serveAs(auth.RoleStudent, 1, h.Get, r); w.Code != http.StatusBadRequest {
			t.Fatalf("Get bad id status = %d, want 400", w.Code)
		}
		r = httptest.NewRequest(http.MethodGet, "/api/affairs/requests/1", nil)
		r.SetPathValue("id", "1")
		if w := serveAs(auth.RoleLecturer, 3, h.Get, r); w.Code != http.StatusForbidden {
			t.Fatalf("Get lecturer status = %d, want 403", w.Code)
		}
	})

	t.Run("Review invalid ID, JSON, role, and validation", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodPatch, "/api/affairs/requests/0", bytes.NewBufferString(`{}`))
		r.SetPathValue("id", "0")
		if w := serveAs(auth.RoleAffairsStaff, 5, h.Review, r); w.Code != http.StatusBadRequest {
			t.Fatalf("Review bad id status = %d, want 400", w.Code)
		}
		r = httptest.NewRequest(http.MethodPatch, "/api/affairs/requests/1", bytes.NewBufferString("{bad"))
		r.SetPathValue("id", "1")
		if w := serveAs(auth.RoleAffairsStaff, 5, h.Review, r); w.Code != http.StatusBadRequest {
			t.Fatalf("Review bad JSON status = %d, want 400", w.Code)
		}
		r = httptest.NewRequest(http.MethodPatch, "/api/affairs/requests/1", bytes.NewBufferString(`{"status":"APPROVED","version":2,"reason":"ok"}`))
		r.SetPathValue("id", "1")
		if w := serveAs(auth.RoleStudent, 1, h.Review, r); w.Code != http.StatusForbidden {
			t.Fatalf("Review non-staff status = %d, want 403", w.Code)
		}
		r = httptest.NewRequest(http.MethodPatch, "/api/affairs/requests/1", bytes.NewBufferString(`{"status":"APPROVED","version":2,"reason":" "}`))
		r.SetPathValue("id", "1")
		if w := serveAs(auth.RoleAffairsStaff, 5, h.Review, r); w.Code != http.StatusBadRequest {
			t.Fatalf("Review empty reason status = %d, want 400", w.Code)
		}
	})

	t.Run("fail error mapping", func(t *testing.T) {
		for _, tc := range []struct {
			err  error
			want int
		}{
			{&ValidationError{Message: "bad"}, http.StatusBadRequest},
			{ErrRequestNotFound, http.StatusNotFound},
			{&ConflictError{Message: "stale", Current: StatusApproved, Version: 3}, http.StatusConflict},
			{ErrForbidden, http.StatusForbidden},
			{errors.New("unexpected"), http.StatusInternalServerError},
		} {
			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodGet, "/api/affairs/requests", nil)
			h.fail(w, r, "test", tc.err)
			if w.Code != tc.want {
				t.Errorf("fail(%v) status = %d, want %d", tc.err, w.Code, tc.want)
			}
		}
	})
}
