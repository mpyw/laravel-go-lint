// Package middlewareexclusion defines an analyzer that reports the calls that
// leave out or replace a middleware and match none, such as
// route.Without(middleware.TrimStrings{}), after which the middleware runs as
// it did. It reports too a Without of one check of scopes that takes off another. The framework
// gives no message.
package middlewareexclusion

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/route/exclusion"
	"github.com/mpyw/laravel-go-lint/internal/route/unscoped"
)

// Analyzer reports the exclusions and replacements of middleware that match
// none, or more than they name.
var Analyzer = &analysis.Analyzer{
	Name:     "middlewareexclusion",
	Doc:      "report calls that leave out or replace no middleware, such as route.Without(middleware.TrimStrings{}), which runs on every request before the route is chosen, or Without(web.MiddlewareFunc(func...)), since a function literal matches only itself, and report Without(auth.RequireScopes(\"a\")) on a route with another check of scopes, which it takes off too",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/middleware/#middlewareexclusion",
	Requires: []*analysis.Analyzer{inspect.Analyzer, exclusion.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		exclusion.Literals(pass)
		exclusion.Global(pass)
		unscoped.Run(pass)

		return nil, nil
	},
}
