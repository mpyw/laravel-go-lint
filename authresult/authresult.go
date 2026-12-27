// Package authresult defines an analyzer that reports the checks of who may do what that
// refuse nobody, since the code drops their outcome: auth.Authorize(r, ability) as a
// statement of its own, _, err := auth.Can(r, ability), whose error is nil for a user who
// may not, or web.Fail(err) without a return. The framework gives no message, and the code
// after the check runs for everyone.
//
// It reports the checks of a token's scopes that name none too: auth.RequireScopes(), which
// refuses no token, and auth.RequireAnyScope(), which refuses everyone.
package authresult

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/auth/enforce"
	"github.com/mpyw/laravel-go-lint/internal/auth/scope"
)

// Analyzer reports the checks and refusals whose outcome is dropped, and those that name nothing.
var Analyzer = &analysis.Analyzer{
	Name:     "authresult",
	Doc:      "report checks that refuse nobody because their outcome is dropped, such as auth.Authorize(r, ability) as a statement of its own, _, err := auth.Can(r, ability), whose error is nil for a user who may not, web.Fail(err) without a return, and auth.RequireScopes() without a scope, which refuses no token",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/auth/#authresult",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		enforce.Run(pass)
		scope.Run(pass)

		return nil, nil
	},
}
