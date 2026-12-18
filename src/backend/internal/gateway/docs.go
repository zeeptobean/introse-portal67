package gateway

import (
	"net/http"

	"github.com/zeeptobean/introse-portal67/src/backend/openapi"
)

// scalarScript loads a pinned Scalar API Reference build. Update the version
// and the integrity hash together:
//
//	curl -sL <src> | openssl dgst -sha384 -binary | openssl base64 -A
const scalarScript = `<script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference@1.86.0/dist/browser/standalone.js"` +
	` integrity="sha384-DDYmo68w/RBJryxXYCoQr5OIiFWIGLhHWzsjZz2xGigSXM23B62MTB0fSkQdfOsU" crossorigin="anonymous"></script>`

// The reference sends requests to the page's own origin. Paste the
// access_token from "POST /api/auth/login" into its Bearer authentication to
// call protected routes. proxyUrl is left unset so no request leaves the
// browser for a third party.
const docsPage = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Portal67 API</title>
</head>
<body>
<div id="app"></div>
` + scalarScript + `
<script>
Scalar.createApiReference("#app", {
  url: "/api/openapi.yaml",
  servers: [{ url: window.location.origin, description: "This gateway" }],
  withDefaultFonts: false,
});
</script>
</body>
</html>
`

// Docs serves the API reference at GET /api/docs and the OpenAPI contract at
// GET /api/openapi.yaml, and passes every other request to next. Mount it only
// in development: the page loads Scalar from a CDN.
func Docs(next http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/docs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write([]byte(docsPage))
	})
	mux.HandleFunc("GET /api/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(openapi.Spec)
	})
	mux.Handle("/", next)
	return mux
}
