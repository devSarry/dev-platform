package renderer

import _ "embed"

// SchemaJSON is the version 1 App settings JSON Schema. API handlers and the
// portal serve it to validate forms.
//
//go:embed schema/app-settings.v1.json
var SchemaJSON []byte
