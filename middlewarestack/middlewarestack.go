// Package middlewarestack defines an analyzer of the middleware that an application adds to
// a stack: a setting that only loosens a default middleware, given to another one added
// beside it, and a middleware.HandleCORS that lets other sites in.
package middlewarestack

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/app/cors"
	"github.com/mpyw/laravel-go-lint/internal/app/stack"
)

// Analyzer reports the middleware that an application adds to loosen a default one, and a
// HandleCORS that lets other sites in.
var Analyzer = &analysis.Analyzer{
	Name:     "middlewarestack",
	Doc:      "report a setting that only loosens a default middleware, such as middleware.ValidateCSRFToken{Except: ...}, given to m.Web.Append, which leaves the default one in the stack, and a middleware.HandleCORS that lets every site call with the visitor's cookies, or whose pattern of an origin matches the origin of another site",
	URL:      "https://mpyw.github.io/laravel-go-lint/app/#middlewarestack",
	Requires: []*analysis.Analyzer{inspect.Analyzer, stack.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		stack.Run(pass)
		cors.Run(pass)

		return nil, nil
	},
}
