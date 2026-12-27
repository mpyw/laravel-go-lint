// Package middlewarestack defines an analyzer of what an application's function does to its
// laravel.Middleware: a setting that only loosens a default middleware, given to another one
// added beside it, and a constant of TrustedProxies, TrustedHeaders, or TokenPrefix that stops
// the boot.
package middlewarestack

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/app/stack"
)

// Analyzer reports the middleware that an application adds to loosen a default one, and the
// settings that laravel.New refuses.
var Analyzer = &analysis.Analyzer{
	Name:     "middlewarestack",
	Doc:      "report a setting that only loosens a default middleware, such as middleware.ValidateCSRFToken{Except: ...}, given to m.Web.Append, which leaves the default one in the stack, and an entry of m.TrustedProxies or m.TrustedHeaders, or an m.TokenPrefix, that laravel.New refuses",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/middleware/#middlewarestack",
	Requires: []*analysis.Analyzer{inspect.Analyzer, stack.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		stack.Run(pass)

		return nil, nil
	},
}
