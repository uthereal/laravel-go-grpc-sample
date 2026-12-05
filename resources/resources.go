// Package resources embeds the application's HTML view templates under
// resources/views.
package resources

import (
	"embed"
	"io/fs"
)

// viewsFS embeds the HTML templates under resources/views.
//
//go:embed views
var viewsFS embed.FS

// Views exposes the embedded template filesystem rooted at views.
var Views = mustSubViews()

// mustSubViews returns the views subdirectory of viewsFS or panics.
func mustSubViews() fs.FS {
	sub, err := fs.Sub(viewsFS, "views")
	if err != nil {
		panic(err)
	}
	return sub
}
