// Package resources embeds the views.
package resources

import (
	"embed"
	"io/fs"
)

//go:embed views
var files embed.FS

// Views are the templates of the folder views.
var Views = views()

func views() fs.FS {
	views, err := fs.Sub(files, "views")
	if err != nil {
		panic(err)
	}

	return views
}
