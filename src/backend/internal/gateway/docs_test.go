package gateway

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zeeptobean/introse-portal67/src/backend/internal/routing"
	"github.com/zeeptobean/introse-portal67/src/backend/openapi"
)

func TestDocsServesReferenceAndSpecAndFallsThrough(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})
	handler := Docs(next)

	for _, tc := range []struct {
		method, path string
		code         int
		contentType  string
		contains     string
	}{
		{http.MethodGet, "/api/docs", http.StatusOK, "text/html; charset=utf-8", scalarScript},
		{http.MethodGet, "/api/openapi.yaml", http.StatusOK, "application/yaml", "openapi: 3.1.0"},
		{http.MethodPost, "/api/docs", http.StatusTeapot, "", ""},
		{http.MethodGet, "/api/academic/terms", http.StatusTeapot, "", ""},
	} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.code {
			t.Fatalf("%s %s: got %d, want %d", tc.method, tc.path, w.Code, tc.code)
		}
		if tc.contentType != "" && w.Header().Get("Content-Type") != tc.contentType {
			t.Fatalf("%s %s: content type %q", tc.method, tc.path, w.Header().Get("Content-Type"))
		}
		if !strings.Contains(w.Body.String(), tc.contains) {
			t.Fatalf("%s %s: body does not contain %q", tc.method, tc.path, tc.contains)
		}
	}
}

// TestSpecListsEveryGatewayRoute fails when a route is added to or removed
// from the gateway without updating openapi/openapi.yaml.
func TestSpecListsEveryGatewayRoute(t *testing.T) {
	path := regexp.MustCompile(`^  (/api/\S+):\s*$`)
	method := regexp.MustCompile(`^    (get|post|put|patch|delete):\s*$`)
	var documented []string
	current := ""
	for _, line := range strings.Split(strings.ReplaceAll(string(openapi.Spec), "\r\n", "\n"), "\n") {
		if m := path.FindStringSubmatch(line); m != nil {
			current = m[1]
			continue
		}
		if m := method.FindStringSubmatch(line); m != nil && current != "" &&
			current != "/api/health" && current != "/api/ready" {
			documented = append(documented, strings.ToUpper(m[1])+" "+current)
		}
	}
	var served []string
	for _, routes := range routing.Routes {
		served = append(served, routes...)
	}
	slices.Sort(documented)
	slices.Sort(served)
	if !slices.Equal(documented, served) {
		t.Fatalf("openapi.yaml is out of sync with routing.Routes\ndocumented: %v\nserved:     %v", documented, served)
	}
}
