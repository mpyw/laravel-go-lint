// Package dbmigrate defines an analyzer that reports the mistakes in a
// migration that go.laravel.com/db refuses when it runs. Today it reports a
// column default that the framework can't write as SQL, such as a constant of
// a string type of the application's in
// table.String("status").Default(StatusDraft), and a db.Raw with arguments.
// The blueprint keeps the error, and schema.Create or schema.Alter returns it
// before any SQL runs.
package dbmigrate

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/database/defaults"
)

// Analyzer reports column defaults that the framework refuses.
var Analyzer = &analysis.Analyzer{
	Name:     "dbmigrate",
	Doc:      "report column defaults that the schema builder of go.laravel.com/db refuses, such as a time.Duration, a value of a type defined as string, or a db.Raw with arguments, given to Default",
	URL:      "https://mpyw.github.io/laravel-go-lint/database/#column-defaults",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		defaults.Run(pass)
		return nil, nil
	},
}
