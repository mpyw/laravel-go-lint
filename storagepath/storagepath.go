// Package storagepath defines an analyzer that reports the storage paths that
// every disk refuses, such as "/avatars/1.png", so that the call fails each time
// that it runs, and an upload that is stored under the name that its visitor
// sends, so that another replaces it.
package storagepath

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/infra/path"
	"github.com/mpyw/laravel-go-lint/internal/infra/upload"
)

// Analyzer reports the storage paths that every disk refuses, and uploads that are stored
// under the name that the visitor sends.
var Analyzer = &analysis.Analyzer{
	Name:     "storagepath",
	Doc:      "report a storage path that every disk refuses: one that starts with a slash, climbs with .., has a backslash or a control character, or names no file, and an upload stored under the name that its visitor sends, on a disk of the application",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/storage/#storagepath",
	Requires: []*analysis.Analyzer{inspect.Analyzer, upload.Forms},
	Run: func(pass *analysis.Pass) (any, error) {
		path.Run(pass)
		upload.Run(pass)

		return nil, nil
	},
}
