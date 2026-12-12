// Package defaults holds the built-in locations and webcams. Replace them with
// AURORA_LOCATIONS_FILE / AURORA_WEBCAMS_FILE (same JSON format).
package defaults

import _ "embed"

//go:embed locations.json
var Locations []byte

//go:embed webcams.json
var Webcams []byte
