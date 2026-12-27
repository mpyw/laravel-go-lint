// Package modelcolumn defines an analyzer that reports column names that
// calls into go.laravel.com/model pass and the framework would panic on,
// types passed as models that it can't read as one, and the Username of an
// auth.ModelUsers that names no column of its user type. It also reports, in words
// of ours, a condition that compares a column stored encrypted, which nothing equals.
// Across packages, it reports the users of auth.Session and of the functions of auth, without
// a provider of their own, whose model lacks a column that auth.ModelUsers reads or writes.
package modelcolumn

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/auth/setup"
	"github.com/mpyw/laravel-go-lint/internal/model/check"
	"github.com/mpyw/laravel-go-lint/internal/model/encrypted"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
)

// Analyzer reports column names that the framework would panic on.
var Analyzer = &analysis.Analyzer{
	Name:     "modelcolumn",
	Doc:      "report column names passed to go.laravel.com/model that it would panic on, the columns that auth.ModelUsers reads and a user model lacks, and conditions, such as WhereEq or model.Unique, on a crypt.Encrypted column, which no value equals",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/models/#modelcolumn",
	Requires: []*analysis.Analyzer{inspect.Analyzer, tables.Analyzer, setup.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		check.Run(pass, check.Columns)
		encrypted.Run(pass, schema.NewReader(pass.ResultOf[tables.Analyzer].(tables.Tables).Lookup))
		for _, d := range pass.ResultOf[setup.Analyzer].(setup.Reports).Columns {
			pass.Report(d)
		}
		return nil, nil
	},
}
