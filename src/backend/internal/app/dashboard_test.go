package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDashboardPartial(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer sample" {
			t.Error("missing token")
		}
		switch r.URL.Path {
		case "/api/grades/mine":
			w.WriteHeader(503)
		case "/api/affairs/requests/mine":
			_, _ = w.Write([]byte(`[{"status":"SUBMITTED","purpose":"pending"},{"status":"COMPLETED","purpose":"old"}]`))
		default:
			_, _ = w.Write([]byte("[]"))
		}
	}))
	defer s.Close()
	for _, owner := range []string{"REGISTRATION", "GRADES", "AFFAIRS"} {
		t.Setenv(owner+"_URL", s.URL)
	}
	r := httptest.NewRequest("GET", "/api/academic/dashboard", nil)
	r.Header.Set("Authorization", "Bearer sample")
	w := httptest.NewRecorder()
	dashboard(w, r)
	body := w.Body.String()
	if !strings.Contains(body, `"unavailable":["grades"]`) || !strings.Contains(body, `"grades":null`) || !strings.Contains(body, "pending") || strings.Contains(body, "old") {
		t.Fatal(body)
	}
}
