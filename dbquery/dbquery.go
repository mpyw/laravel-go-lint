// Package dbquery defines an analyzer that reports the mistakes in a query
// that go.laravel.com/db's builder keeps as an error, which the method that
// runs the query returns. Today it reports a constant operator that the
// builder refuses, such as "in" in db.Table("users").Where("id", "in", ids),
// in a method of db.Query or of model.Builder, which passes it to one.
package dbquery

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/database/operator"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
)

// Analyzer reports operators that the query builder refuses.
var Analyzer = &analysis.Analyzer{
	Name:     "dbquery",
	Doc:      "report operators passed to go.laravel.com/db's query builder, or to go.laravel.com/model's, that it refuses, such as in or ==",
	URL:      "https://mpyw.github.io/laravel-go-lint/database/#what-it-reports",
	Requires: []*analysis.Analyzer{inspect.Analyzer, tables.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		operator.Run(pass)
		return nil, nil
	},
}
