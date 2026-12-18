package documents

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/auth"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/platform/authn"
)

func TestDocumentModelHelpers(t *testing.T) {
	for _, rt := range []RequestType{TypeEnrollmentConfirmation, TypeTranscript, TypeOther} {
		if !rt.valid() {
			t.Errorf("%q.valid() = false, want true", rt)
		}
	}
	for _, rt := range []RequestType{"", "certificate", "TRANSCRIPT"} {
		if rt.valid() {
			t.Errorf("%q.valid() = true, want false", rt)
		}
	}

	for _, st := range []Status{StatusPending, StatusApproved, StatusRejected} {
		if !st.valid() {
			t.Errorf("%q.valid() = false, want true", st)
		}
	}
	for _, st := range []Status{"", "draft", "APPROVED"} {
		if st.valid() {
			t.Errorf("%q.valid() = true, want false", st)
		}
	}

	if got := (&ValidationError{Message: "invalid input"}).Error(); got != "invalid input" {
		t.Errorf("ValidationError.Error() = %q, want %q", got, "invalid input")
	}
}

func TestSubmitValidation(t *testing.T) {
	svc := NewService(nil)
	student := auth.User{ID: 1, Role: auth.RoleStudent}

	tests := []struct {
		name  string
		input SubmitInput
	}{
		{"invalid request type", SubmitInput{RequestType: RequestType("certificate"), Purpose: "Scholarship"}},
		{"empty request type", SubmitInput{RequestType: RequestType(""), Purpose: "Scholarship"}},
		{"empty purpose", SubmitInput{RequestType: TypeTranscript, Purpose: ""}},
		{"whitespace purpose", SubmitInput{RequestType: TypeEnrollmentConfirmation, Purpose: " \t\n  "}},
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

	// Exactly 1000 multi-byte runes (2000 bytes) must be accepted by rune validation.
	if err := validateText("purpose", strings.Repeat("á", maxTextLength)); err != nil {
		t.Fatalf("validateText(1000 multi-byte runes) = %v, want nil", err)
	}
}

func TestListValidationAndAccess(t *testing.T) {
	svc := NewService(nil)
	student := auth.User{ID: 1, Role: auth.RoleStudent}
	lecturer := auth.User{ID: 3, Role: auth.RoleLecturer}
	unknown := auth.User{ID: 9, Role: auth.Role("guest")}

	badStatus := Status("cancelled")
	if _, err := svc.List(t.Context(), student, &badStatus); !errors.As(err, new(*ValidationError)) {
		t.Fatalf("List(invalid status) error = %v, want *ValidationError", err)
	}

	pending := StatusPending
	for _, tc := range []struct {
		name   string
		viewer auth.User
		status *Status
	}{
		{"lecturer nil status", lecturer, nil},
		{"lecturer valid status", lecturer, &pending},
		{"unknown role", unknown, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := svc.List(t.Context(), tc.viewer, tc.status); !errors.Is(err, ErrForbidden) {
				t.Fatalf("List() error = %v, want ErrForbidden", err)
			}
		})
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

func TestDecideValidationAndAccess(t *testing.T) {
	svc := NewService(nil)
	validInput := DecisionInput{Status: StatusApproved, Comment: "Ready for pickup"}

	for _, actor := range []auth.User{
		{ID: 1, Role: auth.RoleStudent},
		{ID: 3, Role: auth.RoleLecturer},
		{ID: 9, Role: auth.Role("")},
	} {
		t.Run("forbidden/"+string(actor.Role), func(t *testing.T) {
			if _, err := svc.Decide(t.Context(), actor, 1, validInput); !errors.Is(err, ErrForbidden) {
				t.Fatalf("Decide(role=%q) error = %v, want ErrForbidden", actor.Role, err)
			}
		})
	}

	staff := auth.User{ID: 5, Role: auth.RoleAffairsStaff}
	tests := []struct {
		name  string
		input DecisionInput
	}{
		{"pending status", DecisionInput{Status: StatusPending, Comment: "Not allowed"}},
		{"unknown status", DecisionInput{Status: Status("unknown"), Comment: "Not allowed"}},
		{"empty status", DecisionInput{Status: Status(""), Comment: "Not allowed"}},
		{"empty comment", DecisionInput{Status: StatusApproved, Comment: ""}},
		{"whitespace comment", DecisionInput{Status: StatusRejected, Comment: " \t\n "}},
		{"comment exceeds 1000 unicode runes", DecisionInput{Status: StatusApproved, Comment: strings.Repeat("ệ", maxTextLength+1)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Decide(t.Context(), staff, 1, tt.input)
			var vErr *ValidationError
			if !errors.As(err, &vErr) {
				t.Fatalf("Decide() error = %v, want *ValidationError", err)
			}
		})
	}

	if err := validateText("comment", strings.Repeat("ệ", maxTextLength)); err != nil {
		t.Fatalf("validateText(1000 multi-byte runes) = %v, want nil", err)
	}
}

func TestDocumentHandlerValidationAndErrorMapping(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	h := NewHandler(NewService(nil))

	serveAs := func(role auth.Role, userID int64, fn http.HandlerFunc, r *http.Request) *httptest.ResponseRecorder {
		r.Header.Set(authn.IdentityHeader, authn.Sign(priv, authn.Identity{UserID: userID, Role: string(role)}, "affairs"))
		w := httptest.NewRecorder()
		auth.RequireServiceIdentity([]ed25519.PublicKey{pub}, "affairs")(fn).ServeHTTP(w, r)
		return w
	}

	t.Run("Submit bad JSON and validation error", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodPost, "/api/affairs/document-requests", bytes.NewBufferString("{bad"))
		if w := serveAs(auth.RoleStudent, 1, h.Submit, r); w.Code != http.StatusBadRequest {
			t.Fatalf("Submit bad JSON status = %d, want 400", w.Code)
		}
		r = httptest.NewRequest(http.MethodPost, "/api/affairs/document-requests", bytes.NewBufferString(`{"request_type":"bad","purpose":"ok"}`))
		if w := serveAs(auth.RoleStudent, 1, h.Submit, r); w.Code != http.StatusBadRequest {
			t.Fatalf("Submit validation status = %d, want 400", w.Code)
		}
	})

	t.Run("List invalid status and forbidden lecturer", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodGet, "/api/affairs/document-requests?status=bad", nil)
		if w := serveAs(auth.RoleStudent, 1, h.List, r); w.Code != http.StatusBadRequest {
			t.Fatalf("List invalid status = %d, want 400", w.Code)
		}
		r = httptest.NewRequest(http.MethodGet, "/api/affairs/document-requests", nil)
		if w := serveAs(auth.RoleLecturer, 3, h.List, r); w.Code != http.StatusForbidden {
			t.Fatalf("List lecturer status = %d, want 403", w.Code)
		}
	})

	t.Run("Get invalid ID and forbidden lecturer", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodGet, "/api/affairs/document-requests/abc", nil)
		r.SetPathValue("id", "abc")
		if w := serveAs(auth.RoleStudent, 1, h.Get, r); w.Code != http.StatusBadRequest {
			t.Fatalf("Get bad id status = %d, want 400", w.Code)
		}
		r = httptest.NewRequest(http.MethodGet, "/api/affairs/document-requests/1", nil)
		r.SetPathValue("id", "1")
		if w := serveAs(auth.RoleLecturer, 3, h.Get, r); w.Code != http.StatusForbidden {
			t.Fatalf("Get lecturer status = %d, want 403", w.Code)
		}
	})

	t.Run("Decide invalid ID, JSON, role, and validation", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodPatch, "/api/affairs/document-requests/0", bytes.NewBufferString(`{}`))
		r.SetPathValue("id", "0")
		if w := serveAs(auth.RoleAffairsStaff, 5, h.Decide, r); w.Code != http.StatusBadRequest {
			t.Fatalf("Decide bad id status = %d, want 400", w.Code)
		}
		r = httptest.NewRequest(http.MethodPatch, "/api/affairs/document-requests/1", bytes.NewBufferString("{bad"))
		r.SetPathValue("id", "1")
		if w := serveAs(auth.RoleAffairsStaff, 5, h.Decide, r); w.Code != http.StatusBadRequest {
			t.Fatalf("Decide bad JSON status = %d, want 400", w.Code)
		}
		r = httptest.NewRequest(http.MethodPatch, "/api/affairs/document-requests/1", bytes.NewBufferString(`{"status":"approved","comment":"ok"}`))
		r.SetPathValue("id", "1")
		if w := serveAs(auth.RoleStudent, 1, h.Decide, r); w.Code != http.StatusForbidden {
			t.Fatalf("Decide non-staff status = %d, want 403", w.Code)
		}
		r = httptest.NewRequest(http.MethodPatch, "/api/affairs/document-requests/1", bytes.NewBufferString(`{"status":"pending","comment":"ok"}`))
		r.SetPathValue("id", "1")
		if w := serveAs(auth.RoleAffairsStaff, 5, h.Decide, r); w.Code != http.StatusBadRequest {
			t.Fatalf("Decide validation status = %d, want 400", w.Code)
		}
	})

	t.Run("fail error mapping", func(t *testing.T) {
		for _, tc := range []struct {
			err  error
			want int
		}{
			{&ValidationError{Message: "bad"}, http.StatusBadRequest},
			{ErrRequestNotFound, http.StatusNotFound},
			{ErrAlreadyDecided, http.StatusConflict},
			{ErrForbidden, http.StatusForbidden},
			{errors.New("unexpected"), http.StatusInternalServerError},
		} {
			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodGet, "/api/affairs/document-requests", nil)
			h.fail(w, r, "test", tc.err)
			if w.Code != tc.want {
				t.Errorf("fail(%v) status = %d, want %d", tc.err, w.Code, tc.want)
			}
		}
	})
}
