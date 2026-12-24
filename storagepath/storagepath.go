// Package storagepath defines an analyzer that reports the storage paths that
// every disk refuses, such as "/avatars/1.png", so that the call fails each time
// that it runs.
package storagepath

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/infra/path"
)

// Analyzer reports the storage paths that every disk refuses.
var Analyzer = &analysis.Analyzer{
	Name:     "storagepath",
	Doc:      "report a storage path that every disk refuses: one that starts with a slash, climbs with .., has a backslash or a control character, or names no file",
	URL:      "https://mpyw.github.io/laravel-go-lint/infra/#storagepath",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		path.Run(pass)

		return nil, nil
	},
}
