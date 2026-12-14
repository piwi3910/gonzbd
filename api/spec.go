// Package openapi embeds the OpenAPI document of the native API (api/openapi.yaml), the source
// of truth for /api/v1 (GONZBD-ADR-18). The server reads it for the Deprecation header; a test
// checks it against the routes the server registers.
package openapi

import _ "embed"

// Spec is the OpenAPI document.
//
//go:embed openapi.yaml
var Spec []byte
