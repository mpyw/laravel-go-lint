// Package authlookup defines an analyzer that reports a lookup of a user that gives the
// query's not-found error, where auth asks for nil and nil.
package authlookup

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/auth/lookup"
)

// Analyzer reports the lookups of users that return a query's not-found error.
var Analyzer = &analysis.Analyzer{
	Name:     "authlookup",
	Doc:      "report a Find, FindForLogin, or FindByEmail of auth.Users, or a guard of auth.Via, that returns a query's not-found error and not nil, nil",
	URL:      "https://mpyw.github.io/laravel-go-lint/auth/#authlookup",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		lookup.Run(pass)

		return nil, nil
	},
}
