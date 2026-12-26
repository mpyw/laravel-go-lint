// Package authuser defines an analyzer that reports the code that reads the
// logged-in user of go.laravel.com/auth as a type that no guard can log in. The
// framework panics each time such code runs, for a guest too.
package authuser

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/auth/usertype"
)

// Analyzer reports reads of the logged-in user as a type that can't be one.
var Analyzer = &analysis.Analyzer{
	Name:     "authuser",
	Doc:      "report reads of the logged-in user, such as auth.User[models.Team](ctx), that panic each time, since the type doesn't implement auth.Authenticatable and so no guard can log it in, as a user model whose auth methods have pointer receivers",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/auth/#authuser",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		usertype.Run(pass)

		return nil, nil
	},
}
