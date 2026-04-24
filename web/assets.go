package web

import "embed"

// Assets contains the UI template and static files served by the app.
//
//go:embed templates/*.html static/*.css
var Assets embed.FS
