// Package dbnotfound defines an analyzer that reports a comparison of the error
// of a query with sql.ErrNoRows by == or !=, which never finds that a row is
// missing: go.laravel.com/db returns a *db.NotFoundError, which only errors.Is
// matches.
package dbnotfound

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/database/notfound"
	"github.com/mpyw/laravel-go-lint/internal/lazyssa"
)

// Analyzer reports the comparisons with sql.ErrNoRows that a missing row never
// matches.
var Analyzer = &analysis.Analyzer{
	Name:     "dbnotfound",
	Doc:      "report err == sql.ErrNoRows, err != sql.ErrNoRows, and case sql.ErrNoRows of the error of a query of go.laravel.com/db or go.laravel.com/model, which returns a *db.NotFoundError for a missing row, so that only errors.Is matches it",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/database/#dbnotfound",
	Requires: []*analysis.Analyzer{inspect.Analyzer, lazyssa.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		notfound.Run(pass)

		return nil, nil
	},
}
