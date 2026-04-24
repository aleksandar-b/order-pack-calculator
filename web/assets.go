package web

import "embed"

// Assets contains the UI template and static files served by the app.
//
//go:embed templates/*.html static
var Assets embed.FS
