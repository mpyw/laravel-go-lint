// Package middlewarestack defines an analyzer of the stacks that the function of
// laravel.Options.Middleware changes: a setting that only loosens a default middleware,
// given to another one added beside it.
package middlewarestack

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/app/removed"
	"github.com/mpyw/laravel-go-lint/internal/app/stack"
)

// Analyzer reports the middleware that an application adds to loosen a default one.
var Analyzer = &analysis.Analyzer{
	Name:     "middlewarestack",
	Doc:      "report a setting that only loosens a default middleware, such as middleware.ValidateCSRFToken{Except: ...}, given to m.Web.Append, which leaves the default one in the stack",
	URL:      "https://mpyw.github.io/laravel-go-lint/app/#middlewarestack",
	Requires: []*analysis.Analyzer{inspect.Analyzer, removed.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		stack.Run(pass)

		return nil, nil
	},
}
