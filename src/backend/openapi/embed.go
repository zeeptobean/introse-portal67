// Package openapi embeds the public API contract served by the gateway.
package openapi

import _ "embed"

// Spec is the OpenAPI 3.1 description of every public gateway route.
//
//go:embed openapi.yaml
var Spec []byte
