// Package authlookup defines an analyzer that reports how auth finds its users where that
// goes wrong without a word: a lookup that gives the query's not-found error, where auth
// asks for nil and nil, and a Username of auth.Session that the registered Users never
// looks up.
package authlookup

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/auth/lookup"
	"github.com/mpyw/laravel-go-lint/internal/auth/username"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
)

// Analyzer reports the lookups of users that answer otherwise than auth asks.
var Analyzer = &analysis.Analyzer{
	Name:     "authlookup",
	Doc:      "report a Find, FindForLogin, or FindByEmail of auth.Users, or a guard of auth.Via, that returns a query's not-found error and not nil, nil, and a Username of auth.Session that the Users given to laravel.Users never looks up",
	URL:      "https://mpyw.github.io/laravel-go-lint/auth/#authlookup",
	Requires: []*analysis.Analyzer{inspect.Analyzer, tables.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		lookup.Run(pass)
		username.Run(pass)

		return nil, nil
	},
}
