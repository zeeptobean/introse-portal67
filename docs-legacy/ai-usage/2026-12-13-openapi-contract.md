# AI Usage Log for the OpenAPI Contract and API Reference

- **Date** December 13, 2026
- **Phase gate** PA5 implementation and testing
- **Tool** Claude Code
- **Input prompt** “write the openapi contract only”, then “add it to prototype v2, load it from cdn”
- **Objective** Give frontend developers a contract for the public gateway API and a page to read and try it.

## Output

Claude wrote `src/backend/openapi/openapi.yaml`, an OpenAPI 3.1 description of the 27 public gateway routes and the health checks. It was derived from the route table, handlers, and models. It records the session cookie, the bare `{"error": ...}` error body, string-encoded IDs, nullable fields, validation limits, and the error messages for each status code. The spec is embedded in the gateway. With `PORTAL67_DOCS=1`, the gateway serves it at `/api/openapi.yaml` and serves a Scalar API reference at `/api/docs`. The page loads a pinned Scalar build from jsDelivr with a subresource integrity hash. It sends requests to its own origin, so logging in from the page reuses the session cookie. Compose enables the flag by default. The Dockerfile, `.dockerignore`, `.env.example`, and README were updated.

## Verification and review

`redocly lint` reported the spec valid, with three warnings for a missing license and for health checks without 4xx responses. A new test fails when the spec and `routing.Routes` list different routes. Another test covers the docs routes and the fallthrough to the API. `go vet` and `go test ./...` passed. A locally built gateway returned 200 for `/api/docs` and `/api/openapi.yaml`, and 401 for `/api/terms` without a session. Response shapes were read from the code, not checked against a running stack. The Docker image build and the in-browser login flow on the docs page were not run. Team review is pending.
