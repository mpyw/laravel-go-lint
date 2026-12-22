// Package dbquery defines an analyzer that reports the mistakes in a query
// that go.laravel.com/db's builder keeps as an error, which the method that
// runs the query returns. Today it reports a constant operator that the
// builder refuses, such as "in" in db.Table("users").Where("id", "in", ids),
// and a value that can't be a list, such as an int64 in WhereIn("id", id) and
// db.In(id). It checks the methods of db.Query and those of model.Builder,
// which pass their arguments to one.
package dbquery

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/database/list"
	"github.com/mpyw/laravel-go-lint/internal/database/operator"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
)

// Analyzer reports operators and lists that the query builder refuses.
var Analyzer = &analysis.Analyzer{
	Name:     "dbquery",
	Doc:      "report operators, such as in or ==, and values that can't be a list, such as an int64 in WhereIn, that the query builders of go.laravel.com/db and go.laravel.com/model refuse",
	URL:      "https://mpyw.github.io/laravel-go-lint/database/#what-it-reports",
	Requires: []*analysis.Analyzer{inspect.Analyzer, tables.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		operator.Run(pass)
		list.Run(pass)
		return nil, nil
	},
}
