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
// the methods of db.DB that scan rows. It checks the updates and deletes of
// db.Query only.
package dbquery

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/database/destination"
	"github.com/mpyw/laravel-go-lint/internal/database/embedding"
	"github.com/mpyw/laravel-go-lint/internal/database/list"
	"github.com/mpyw/laravel-go-lint/internal/database/operator"
	"github.com/mpyw/laravel-go-lint/internal/database/write"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
)

// Analyzer reports operators, lists, and embeddings that the query builder
// refuses, destinations that it can't scan rows into, and updates and deletes
// on a query that can't take them.
var Analyzer = &analysis.Analyzer{
	Name:     "dbquery",
	Doc:      "report operators, such as in or ==, values that can't be a list, such as an int64 in WhereIn, and values that can't be an embedding, such as a []float64 in OrderByVectorDistance, that the query builders of go.laravel.com/db and go.laravel.com/model refuse, destinations that aren't the pointer that a scan needs, such as a slice in GetInto, and updates and deletes on a query with joins, groups, an order, or a limit, or on one that reads a subquery",
	URL:      "https://mpyw.github.io/laravel-go-lint/database/#what-it-reports",
	Requires: []*analysis.Analyzer{inspect.Analyzer, tables.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		operator.Run(pass)
		list.Run(pass)
		embedding.Run(pass)
		destination.Run(pass)
		write.Run(pass)
		return nil, nil
	},
}
