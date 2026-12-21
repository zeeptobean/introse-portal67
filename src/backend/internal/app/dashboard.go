package app

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/academics"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/documents"
	"github.com/zeeptobean/introse-portal67/src/backend/internal/httpx"
)

var dashboardClient = &http.Client{Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// Forward the authenticated student's bearer token to each owner. A failed
// read leaves that block null, never a fabricated zero GPA or empty agenda.
func dashboard(w http.ResponseWriter, r *http.Request) {
	now := time.Now().In(time.FixedZone("ICT", 7*3600))
	date := now.Format(time.DateOnly)
	day := int16((int(now.Weekday())+6)%7 + 2)
	var timetable []academics.TimetableEntry
	var requests []documents.Request
	var grades struct {
		GPA     *float64 `json:"cumulative_gpa"`
		Credits int      `json:"earned_credits"`
	}
	var announcements, windows json.RawMessage
	type block struct {
		name, owner, path string
		dst               any
	}
	blocks := []block{
		{"today", "REGISTRATION", "/api/registration/me/timetable", &timetable},
		{"windows", "REGISTRATION", "/api/registration/windows", &windows},
		{"grades", "GRADES", "/api/grades/mine", &grades},
		{"requests", "AFFAIRS", "/api/affairs/requests/mine", &requests},
		{"announcements", "AFFAIRS", "/api/affairs/announcements", &announcements},
	}
	var wg sync.WaitGroup
	ok := make([]bool, len(blocks))
	for i, b := range blocks {
		wg.Go(func() {
			ok[i] = readBlock(r.Context(), os.Getenv(b.owner+"_URL"), b.path, r.Header.Get("Authorization"), b.dst)
		})
	}
	wg.Wait()
	out := map[string]any{"date": date}
	missing := []string{}
	for i, b := range blocks {
		if !ok[i] {
			missing = append(missing, b.name)
			out[b.name] = nil
			continue
		}
		switch b.name {
		case "today":
			sessions := []academics.TimetableEntry{}
			for _, s := range timetable {
				if s.DayOfWeek == day && s.Term.StartsOn <= date && date <= s.Term.EndsOn {
					sessions = append(sessions, s)
				}
			}
			out[b.name] = sessions
		case "requests":
			pending := []documents.Request{}
			for _, d := range requests {
				switch d.Status {
				case documents.StatusSubmitted, documents.StatusUnderReview, documents.StatusRequiresInformation:
					pending = append(pending, d)
				}
			}
			out[b.name] = pending
		default:
			out[b.name] = b.dst
		}
	}
	out["unavailable"] = missing
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, out)
}

func readBlock(ctx context.Context, origin, path, token string, dst any) bool {
	if origin == "" {
		return false
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(origin, "/")+path, nil)
	if err != nil {
		return false
	}
	req.Header.Set("Authorization", token)
	resp, err := dashboardClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	return err == nil && json.Unmarshal(data, dst) == nil
}
