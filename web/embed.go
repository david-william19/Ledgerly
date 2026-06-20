// Package web embeds the compiled React frontend so the API and UI ship as a
// single Go binary (the "monolith"). Run `npm run build` in this directory
// before `go build` so dist/ contains the real assets.
package web

import "embed"

// DistFS holds everything under web/dist (the Vite build output).
// The `all:` prefix ensures dotfiles and _-prefixed files are included too.
//
//go:embed all:dist
var DistFS embed.FS
