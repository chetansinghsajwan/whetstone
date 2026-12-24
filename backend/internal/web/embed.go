// Package web holds the built frontend, which `task build-frontend` writes to dist/.
package web

import (
	"embed"
	"io/fs"
)

// dist is the built page. A fresh checkout has only a .gitkeep in it, so the binary builds before
// the page does.
//
//go:embed all:dist
var dist embed.FS

// Assets returns the files of the built page, with dist/ as the root.
func Assets() fs.FS {
	assets, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // dist is embedded above, so it always exists
	}
	return assets
}
