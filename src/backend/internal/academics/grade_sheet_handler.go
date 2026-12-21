package academics

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/auth"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/httpx"
)

type gradeSheetUpdate struct {
	Status  string `json:"status"`
	Version int64  `json:"version"`
}

func (h *Handler) GradeSheet(w http.ResponseWriter, r *http.Request) {
	id, ok := h.sectionID(w, r, r.PathValue("id"))
	if !ok {
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	sheet, err := h.service.GradeSheet(r.Context(), u.ID, id, u.Role == auth.RoleAcademicStaff)
	if err != nil {
		h.fail(w, r, "read grade sheet", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, sheet)
}

func (h *Handler) SetGradeRubric(w http.ResponseWriter, r *http.Request) {
	id, ok := h.sectionID(w, r, r.PathValue("id"))
	if !ok {
		return
	}
	var in struct {
		Version    *int64           `json:"version"`
		Components []GradeComponent `json:"components"`
	}
	if err := httpx.DecodeJSON(w, r, &in); err != nil || in.Version == nil || *in.Version < 0 ||
		len(in.Components) == 0 || len(in.Components) > 25 {
		httpx.BadRequest(w, "version and 1 to 25 grade components are required")
		return
	}
	seen := make(map[string]bool, len(in.Components))
	for i := range in.Components {
		c := &in.Components[i]
		c.Name = strings.TrimSpace(c.Name)
		if c.Name == "" || utf8.RuneCountInString(c.Name) > 80 || c.Weight < 1 || c.Weight > 10000 || seen[c.Name] {
			httpx.BadRequest(w, "components need unique names and weights between 1 and 10000 basis points")
			return
		}
		seen[c.Name] = true
	}
	version, err := h.service.SetGradeRubric(r.Context(), id, *in.Version, in.Components)
	if err != nil {
		h.fail(w, r, "save grade rubric", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, gradeSheetUpdate{sheetDraft, version})
}

type componentScoreInput struct {
	EnrollmentID string          `json:"enrollment_id"`
	Component    string          `json:"component"`
	Score        json.RawMessage `json:"score"`
}

func (h *Handler) componentScore(r *http.Request, in componentScoreInput) (ComponentScore, error) {
	score, err := parseScore(in.Score)
	if errors.Is(err, errScorePrecision) {
		return ComponentScore{}, err
	}
	if err != nil {
		return ComponentScore{}, &GradeInputError{Message: err.Error()}
	}
	id, err := httpx.ResolveID(r.Context(), in.EnrollmentID, h.service.store.enrollmentByPublicID)
	if errors.Is(err, httpx.ErrInvalidID) || errors.Is(err, pgx.ErrNoRows) {
		return ComponentScore{}, &GradeInputError{Message: "a valid enrollment_id is required"}
	}
	return ComponentScore{EnrollmentID: id, Component: strings.TrimSpace(in.Component), Score: score}, err
}

func (h *Handler) SaveComponentScores(w http.ResponseWriter, r *http.Request) {
	id, ok := h.sectionID(w, r, r.PathValue("id"))
	if !ok {
		return
	}
	var in struct {
		Version int64                 `json:"version"`
		Scores  []componentScoreInput `json:"scores"`
	}
	if err := httpx.DecodeJSON(w, r, &in); err != nil || in.Version <= 0 || len(in.Scores) == 0 {
		httpx.BadRequest(w, "version and component scores are required")
		return
	}
	scores := make([]ComponentScore, len(in.Scores))
	type scoreKey struct {
		enrollmentID int64
		component    string
	}
	seen := make(map[scoreKey]bool, len(scores))
	for i, entry := range in.Scores {
		score, err := h.componentScore(r, entry)
		if err != nil {
			h.fail(w, r, "validate component score", err)
			return
		}
		key := scoreKey{score.EnrollmentID, score.Component}
		if seen[key] {
			httpx.BadRequest(w, "each enrollment and component may appear only once")
			return
		}
		seen[key], scores[i] = true, score
	}
	u, _ := auth.UserFromContext(r.Context())
	version, err := h.service.SaveComponentScores(r.Context(), u.ID, id, in.Version, scores)
	if err != nil {
		h.fail(w, r, "save component scores", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, gradeSheetUpdate{sheetDraft, version})
}

func (h *Handler) SubmitGradeSheet(w http.ResponseWriter, r *http.Request) {
	id, ok := h.sectionID(w, r, r.PathValue("id"))
	if !ok {
		return
	}
	var in struct {
		Version int64 `json:"version"`
	}
	if err := httpx.DecodeJSON(w, r, &in); err != nil || in.Version <= 0 {
		httpx.BadRequest(w, "version is required")
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	version, err := h.service.SubmitGradeSheet(r.Context(), u.ID, id, in.Version)
	if err != nil {
		h.fail(w, r, "submit grade sheet", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, gradeSheetUpdate{sheetSubmitted, version})
}

func (h *Handler) ReviewGradeSheet(w http.ResponseWriter, r *http.Request) {
	h.reviewGradeSheet(w, r, "")
}

func (h *Handler) FinalizeGradeSheet(w http.ResponseWriter, r *http.Request) {
	h.reviewGradeSheet(w, r, sheetFinalized)
}

func (h *Handler) ReturnGradeSheet(w http.ResponseWriter, r *http.Request) {
	h.reviewGradeSheet(w, r, sheetDraft)
}

func (h *Handler) reviewGradeSheet(w http.ResponseWriter, r *http.Request, target string) {
	id, ok := h.sectionID(w, r, r.PathValue("id"))
	if !ok {
		return
	}
	var in struct {
		gradeSheetUpdate
		Reason string `json:"reason"`
	}
	if err := httpx.DecodeJSON(w, r, &in); err != nil || in.Version <= 0 {
		httpx.BadRequest(w, "a valid grade sheet version is required")
		return
	}
	if target != "" {
		if in.Status != "" && in.Status != target {
			httpx.BadRequest(w, "status conflicts with the requested transition")
			return
		}
		in.Status = target
	}
	if in.Status != sheetDraft && in.Status != sheetFinalized {
		httpx.BadRequest(w, "version and a target status of DRAFT or FINALIZED are required")
		return
	}
	in.Reason = strings.TrimSpace(in.Reason)
	if (in.Status == sheetDraft && in.Reason == "") || utf8.RuneCountInString(in.Reason) > 1000 {
		httpx.BadRequest(w, "returning a grade sheet requires a reason of 1 to 1000 characters")
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	version, err := h.service.ReviewGradeSheet(r.Context(), u.ID, id, in.Version, in.Status == sheetFinalized, in.Reason)
	if err != nil {
		h.fail(w, r, "review grade sheet", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, gradeSheetUpdate{in.Status, version})
}

func (h *Handler) FinalizedComponents(w http.ResponseWriter, r *http.Request) {
	id, ok := h.sectionID(w, r, r.PathValue("id"))
	if !ok {
		return
	}
	u, _ := auth.UserFromContext(r.Context())
	items, err := h.service.FinalizedComponents(r.Context(), u.ID, id)
	if err != nil {
		h.fail(w, r, "read finalized components", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, items)
}

func (h *Handler) CorrectGrade(w http.ResponseWriter, r *http.Request) {
	var in struct {
		componentScoreInput
		SectionID string  `json:"section_id"`
		Version   int64   `json:"version"`
		Reason    string  `json:"reason"`
		AppealID  *string `json:"appeal_id,omitempty"`
	}
	if err := httpx.DecodeJSON(w, r, &in); err != nil || in.Version <= 0 {
		httpx.BadRequest(w, "version and a corrected score are required")
		return
	}
	section := r.PathValue("id")
	if section == "" {
		section = in.SectionID
	} else if in.SectionID != "" && in.SectionID != section {
		httpx.BadRequest(w, "section_id conflicts with the path")
		return
	}
	id, ok := h.sectionID(w, r, section)
	if !ok {
		return
	}
	in.Reason = strings.TrimSpace(in.Reason)
	if in.Reason == "" || utf8.RuneCountInString(in.Reason) > 1000 {
		httpx.BadRequest(w, "a reason of 1 to 1000 characters is required")
		return
	}
	score, err := h.componentScore(r, in.componentScoreInput)
	if err != nil {
		h.fail(w, r, "validate grade correction", err)
		return
	}
	if in.AppealID != nil {
		id, err := uuid.Parse(*in.AppealID)
		if err != nil {
			httpx.BadRequest(w, "invalid appeal_id")
			return
		}
		in.AppealID = new(id.String())
	}
	u, _ := auth.UserFromContext(r.Context())
	version, err := h.service.CorrectGrade(r.Context(), u.ID, id, in.Version, score, in.Reason, in.AppealID)
	if err != nil {
		h.fail(w, r, "correct finalized grade", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, gradeSheetUpdate{sheetFinalized, version})
}

func (h *Handler) SubmittedSheets(w http.ResponseWriter, r *http.Request) {
	termID, ok := httpx.QueryID(w, r, "term_id")
	if !ok {
		return
	}
	sheets, err := h.service.store.submittedSheets(r.Context(), termID)
	if err != nil {
		h.fail(w, r, "list submitted sheets", err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, sheets)
}
