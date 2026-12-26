// Package dbmigrate defines an analyzer that reports the mistakes in
// migrations that go.laravel.com/db refuses when they run, and the migrations
// that never run. It reports a column default that the framework can't write
// as SQL, such as a constant of a string type of the application's in
// table.String("status").Default(StatusDraft), and a db.Raw with arguments. It
// also reports the other calls of a blueprint that fail on every database, such
// as table.Enum("status") without values, and table.Foreign("user_id") that
// references no table. The blueprint keeps the error, and schema.Create or
// schema.Alter returns it before any SQL runs.
//
// Two mistakes pass a test on SQLite and fail on the production database: a
// column with After or First in schema.Create, which MySQL and MariaDB refuse,
// and an index with Online in a migration that runs in a transaction, which
// PostgreSQL refuses.
//
// In a package's list of migrations, var All = []db.Migration{...}, it reports
// an entry without a name or a function, and two with one name, which stop
// every migration. It also reports a file of database/migrations that isn't in
// the list, which migrate skips without a word. In a list of seeders, it reports
// one whose name an earlier one has, which db:seed skips without a word too.
package dbmigrate

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/database/blueprint"
	"github.com/mpyw/laravel-go-lint/internal/database/defaults"
	"github.com/mpyw/laravel-go-lint/internal/database/migrations"
	"github.com/mpyw/laravel-go-lint/internal/database/online"
	"github.com/mpyw/laravel-go-lint/internal/database/seeders"
)

// Analyzer reports column defaults and calls of a blueprint that the framework
// or the production database refuses, and mistakes in the lists of migrations and
// seeders.
var Analyzer = &analysis.Analyzer{
	Name:     "dbmigrate",
	Doc:      "report column defaults that the schema builder of go.laravel.com/db refuses, such as a time.Duration, a value of a type defined as string, or a db.Raw with arguments, given to Default, the calls of a blueprint that it refuses, such as an Enum without values or a Foreign that references no table, and mistakes in the migration list All, such as a file of database/migrations that isn't in it, columns placed with After in Create, which MySQL refuses, indexes built with Online in a transaction, which PostgreSQL refuses, and seeders that never run, since an earlier one has their name",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/database/#dbmigrate",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		defaults.Run(pass)
		blueprint.Run(pass)
		migrations.Run(pass)
		online.Run(pass)
		seeders.Run(pass)
		return nil, nil
	},
}
