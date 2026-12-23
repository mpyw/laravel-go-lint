// Package dbquery defines an analyzer that reports the mistakes in a query
// that go.laravel.com/db refuses when it runs. Today it reports a constant
// operator that the builder refuses, such as "in" in
// db.Table("users").Where("id", "in", ids), a value that can't be a list, such
// as an int64 in WhereIn("id", id) and db.In(id), a value that can't be an
// embedding, such as a []float64 in OrderByVectorDistance("embedding", v), and
// a destination that rows can't be scanned into, such as a slice in
// GetInto(ctx, users). The builder keeps the first three as an error, which the
// method that runs the query returns, and the framework panics on the last. It
// checks the methods of db.Query and those of model.Builder, which pass their
// arguments to one, and the functions of db and the methods of db.DB that scan
// rows.
package dbquery

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/database/destination"
	"github.com/mpyw/laravel-go-lint/internal/database/embedding"
	"github.com/mpyw/laravel-go-lint/internal/database/list"
	"github.com/mpyw/laravel-go-lint/internal/database/operator"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
)

// Analyzer reports operators, lists, and embeddings that the query builder
// refuses, and destinations that it can't scan rows into.
var Analyzer = &analysis.Analyzer{
	Name:     "dbquery",
	Doc:      "report operators, such as in or ==, values that can't be a list, such as an int64 in WhereIn, and values that can't be an embedding, such as a []float64 in OrderByVectorDistance, that the query builders of go.laravel.com/db and go.laravel.com/model refuse, and destinations that aren't the pointer that a scan needs, such as a slice in GetInto",
	URL:      "https://mpyw.github.io/laravel-go-lint/database/#what-it-reports",
	Requires: []*analysis.Analyzer{inspect.Analyzer, tables.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		operator.Run(pass)
		list.Run(pass)
		embedding.Run(pass)
		destination.Run(pass)
		return nil, nil
	},
}
