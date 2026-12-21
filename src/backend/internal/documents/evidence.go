package documents

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

const (
	maxAttachmentBytes = 5 << 20
	maxEvidenceBytes   = 15 << 20
	maxEvidenceBody    = 22 << 20
)

type evidencePolicy struct {
	Fields     []string `json:"fields"`
	Attachment bool     `json:"attachment"`
}

func validateEvidence(fields map[string]string, attachments []AttachmentInput) error {
	if len(fields) > 25 {
		return &ValidationError{Message: "at most 25 evidence fields are allowed"}
	}
	for k, v := range fields {
		if strings.TrimSpace(k) != k || k == "" || utf8.RuneCountInString(k) > 80 {
			return &ValidationError{Message: "invalid evidence field name"}
		}
		if err := validateText(k, strings.TrimSpace(v)); err != nil {
			return err
		}
		fields[k] = strings.TrimSpace(v)
	}
	dates := map[string]time.Time{}
	for _, name := range []string{"issue_date", "expiry_date", "exam_date"} {
		if raw, ok := fields[name]; ok {
			date, err := time.Parse(time.DateOnly, raw)
			if err != nil {
				return &ValidationError{Message: name + " must be a date in YYYY-MM-DD format"}
			}
			dates[name] = date
		}
	}
	if issue, expiry := dates["issue_date"], dates["expiry_date"]; !issue.IsZero() && !expiry.IsZero() && !expiry.After(issue) {
		return &ValidationError{Message: "expiry_date must be after issue_date"}
	}
	var total int
	for i := range attachments {
		file := &attachments[i]
		file.OriginalName = strings.TrimSpace(file.OriginalName)
		if file.OriginalName == "" || file.OriginalName == "." || file.OriginalName == ".." ||
			utf8.RuneCountInString(file.OriginalName) > 255 || strings.ContainsAny(file.OriginalName, "/\\") ||
			strings.ContainsFunc(file.OriginalName, unicode.IsControl) {
			return &ValidationError{Message: "invalid attachment filename"}
		}
		if len(file.Content) == 0 || len(file.Content) > maxAttachmentBytes {
			return &ValidationError{Message: "each attachment must be between 1 byte and 5 MiB"}
		}
		total += len(file.Content)
		if total > maxEvidenceBytes {
			return &ValidationError{Message: "attachments must total at most 15 MiB"}
		}
		switch file.MIMEType {
		case "application/pdf", "image/jpeg", "image/png":
			if http.DetectContentType(file.Content) == file.MIMEType {
				continue
			}
		}
		return &ValidationError{Message: "attachment content must match a PDF, JPEG or PNG media type"}
	}
	return nil
}

func checkEvidencePolicy(ctx context.Context, tx pgx.Tx, requestType RequestType, fields map[string]string, attachments []AttachmentInput) error {
	var policy evidencePolicy
	if err := tx.QueryRow(ctx, "SELECT required_evidence FROM request_types WHERE code = $1", requestType).Scan(&policy); err != nil {
		return err
	}
	for _, field := range policy.Fields {
		if fields[field] == "" {
			return &ValidationError{Message: field + " is required for this request type"}
		}
	}
	if policy.Attachment && len(attachments) == 0 {
		return &ValidationError{Message: "this request type requires an attachment"}
	}
	return nil
}

func submissionHash(in SubmitInput) ([]byte, error) {
	in.IdempotencyKey = ""
	payload, err := json.Marshal(in)
	if err != nil {
		return nil, err
	}
	digest := sha256.Sum256(payload)
	return digest[:], nil
}
