// Package modelcolumn defines an analyzer that reports column names that
// calls into go.laravel.com/model pass and the framework would panic on,
// types passed as models that it can't read as one, and the Username of an
// auth.ModelUsers that names no column of its user type. It also reports, in words
// of ours, a condition that compares a column stored encrypted, which nothing equals.
package modelcolumn

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/model/check"
	"github.com/mpyw/laravel-go-lint/internal/model/encrypted"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
)

// Analyzer reports column names that the framework would panic on.
var Analyzer = &analysis.Analyzer{
	Name:     "modelcolumn",
	Doc:      "report column names passed to go.laravel.com/model that it would panic on, and conditions, such as WhereEq or model.Unique, on a crypt.Encrypted column, which no value equals",
	URL:      "https://mpyw.github.io/laravel-go-lint/models/#modelcolumn",
	Requires: []*analysis.Analyzer{inspect.Analyzer, tables.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		check.Run(pass, check.Columns)
		encrypted.Run(pass, schema.NewReader(pass.ResultOf[tables.Analyzer].(tables.Tables).Lookup))
		return nil, nil
	},
}
