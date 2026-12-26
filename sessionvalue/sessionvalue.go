// Package sessionvalue defines an analyzer that reports a value of a session that is
// read as a type that the session never holds. A session keeps its values as JSON, so an
// int64 that was put in it comes back as a float64, and r.Session().Get("id").(int64)
// never holds.
package sessionvalue

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/web/held"
)

// Analyzer reports the assertions and the comparisons of session values that never hold.
var Analyzer = &analysis.Analyzer{
	Name:     "sessionvalue",
	Doc:      "report a session value that is read as a type that JSON never gives back, such as an int64",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/web/#sessionvalue",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		held.Run(pass)

		return nil, nil
	},
}
