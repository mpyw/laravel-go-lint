// Package dbmigrate defines an analyzer that reports the mistakes in
// migrations that go.laravel.com/db refuses when they run, and the migrations
// that never run. It reports a column default that the framework can't write
// as SQL, such as a constant of a string type of the application's in
// table.String("status").Default(StatusDraft), and a db.Raw with arguments.
// The blueprint keeps the error, and schema.Create or schema.Alter returns it
// before any SQL runs.
//
// In a package's list of migrations, var All = []db.Migration{...}, it reports
// an entry without a name or a function, and two with one name, which stop
// every migration. It also reports a file of database/migrations that isn't in
// the list, which migrate skips without a word.
package dbmigrate

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/database/defaults"
	"github.com/mpyw/laravel-go-lint/internal/database/migrations"
)

// Analyzer reports column defaults that the framework refuses, and mistakes in
// the list of migrations.
var Analyzer = &analysis.Analyzer{
	Name:     "dbmigrate",
	Doc:      "report column defaults that the schema builder of go.laravel.com/db refuses, such as a time.Duration, a value of a type defined as string, or a db.Raw with arguments, given to Default, and mistakes in the migration list All, such as a file of database/migrations that isn't in it",
	URL:      "https://mpyw.github.io/laravel-go-lint/database/#what-it-reports",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		defaults.Run(pass)
		migrations.Run(pass)
		return nil, nil
	},
}
