// Package dbquery defines an analyzer that reports the mistakes in a query
// that go.laravel.com/db refuses when it runs. Today it reports a constant
// operator that the builder refuses, such as "in" in
// db.Table("users").Where("id", "in", ids), a value that can't be a list, such
// as an int64 in WhereIn("id", id) and db.In(id), a value that can't be an
// embedding, such as a []float64 in OrderByVectorDistance("embedding", v), a
// destination that rows can't be scanned into, such as a slice in
// GetInto(ctx, users), and an update or delete on a query that can't take it,
// such as db.Table("jobs").OrderBy("id").Limit(10).Delete(ctx). The builder
// keeps the first three as an error, which the method that runs the query
// returns, the framework panics on the fourth, and the method that writes
// returns the last as an error. It checks the methods of db.Query and those of
// model.Builder, which pass their arguments to one, and the functions of db and
// the methods of db.DB that scan rows.
//
// It also reports a db.Rows whose rows lack a column that it is given, or can't
// be rows, a slice that raw SQL binds to in (?), which db.In is for, more values
// than its placeholders, a query in a loop over a cursor of the same
// transaction, an upsert without a unique column, and a LockOnly that names a
// table by another name than its alias. The framework refuses the
// db.Rows, the query over a cursor, and the upsert with an error. The others are
// mistakes that each driver, or the database, answers in its own way.
//
// Last, it reports a loop over a query's iterator that drops its error, and one over
// Chunk whose writes make it skip rows. Nothing fails for either.
package dbquery

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/app/ended"
	"github.com/mpyw/laravel-go-lint/internal/database/bound"
	"github.com/mpyw/laravel-go-lint/internal/database/cursor"
	"github.com/mpyw/laravel-go-lint/internal/database/destination"
	"github.com/mpyw/laravel-go-lint/internal/database/embedding"
	"github.com/mpyw/laravel-go-lint/internal/database/iterated"
	"github.com/mpyw/laravel-go-lint/internal/database/list"
	"github.com/mpyw/laravel-go-lint/internal/database/lockonly"
	"github.com/mpyw/laravel-go-lint/internal/database/operator"
	"github.com/mpyw/laravel-go-lint/internal/database/paged"
	"github.com/mpyw/laravel-go-lint/internal/database/rows"
	"github.com/mpyw/laravel-go-lint/internal/database/upsert"
	"github.com/mpyw/laravel-go-lint/internal/database/write"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
)

// Analyzer reports operators, lists, and embeddings that the query builder
// refuses, destinations that it can't scan rows into, and updates and deletes
// on a query that can't take them, rows that db.Rows can't write, slices bound to
// in (?) without db.In, values that no placeholder takes, queries that a cursor's transaction can't run,
// upserts without a unique column, and names that LockOnly can't lock.
var Analyzer = &analysis.Analyzer{
	Name:     "dbquery",
	Doc:      "report operators, such as in or ==, values that can't be a list, such as an int64 in WhereIn, and values that can't be an embedding, such as a []float64 in OrderByVectorDistance, that the query builders of go.laravel.com/db and go.laravel.com/model refuse, destinations that aren't the pointer that a scan needs, such as a slice in GetInto, and updates and deletes on a query with joins, groups, an order, or a limit, or on one that reads a subquery, a db.Rows with a column that its structs have no field for, a slice bound to in (?) without db.In, more values than the placeholders of raw SQL, a query in a loop over a cursor of the same transaction, an upsert without a unique column, a LockOnly that names a table by another name than its alias, a loop over a query, such as LazyByID, that drops its error, and a write in a loop over Chunk that makes it skip rows",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/database/#dbquery",
	Requires: []*analysis.Analyzer{inspect.Analyzer, tables.Analyzer, ended.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		operator.Run(pass)
		list.Run(pass)
		embedding.Run(pass)
		destination.Run(pass)
		write.Run(pass)
		upsert.Run(pass)
		lockonly.Run(pass)
		rows.Run(pass)
		bound.Run(pass)
		cursor.Run(pass)
		iterated.Run(pass)
		paged.Run(pass)
		return nil, nil
	},
}
