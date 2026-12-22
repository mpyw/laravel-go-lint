// Package builderresult defines an analyzer that reports the calls that have
// no effect because their result is dropped. The scoping methods of a
// go.laravel.com/routing router, and some functions and methods of
// go.laravel.com/middleware, web, and view, return a changed copy and leave
// the value they are given as it was. The framework gives no message.
package builderresult

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/route/builder"
)

// Analyzer reports the dropped results of functions that return a changed
// copy.
var Analyzer = &analysis.Analyzer{
	Name:     "builderresult",
	Doc:      "report calls that have no effect because the changed copy they return is dropped, such as route.Middleware(auth.Authenticate{}) as a statement of its own, after which no route has the middleware",
	URL:      "https://mpyw.github.io/laravel-go-lint/routes/#dropped-results",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		builder.Run(pass)
		return nil, nil
	},
}
