// Package searchquery defines an analyzer that reports the searches of
// go.laravel.com/search that fail, since they filter or sort by a column that the
// model's search tags don't allow, or since their options for the ranking contradict
// each other or the terms, and a limit that has no effect.
package searchquery

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/model/tables"
	"github.com/mpyw/laravel-go-lint/internal/search/chain"
	"github.com/mpyw/laravel-go-lint/internal/search/column"
	"github.com/mpyw/laravel-go-lint/internal/search/limit"
	"github.com/mpyw/laravel-go-lint/internal/search/rank"
)

// Analyzer reports searches that fail, and limits that have no effect.
var Analyzer = &analysis.Analyzer{
	Name:     "searchquery",
	Doc:      "report searches that filter or sort by a column that isn't tagged filterable or sortable, or that the model doesn't have, those that rank by meaning and sort too, or have no terms, and those with a limit that has no effect",
	URL:      "https://mpyw.github.io/laravel-go-lint/search/#searchquery",
	Requires: []*analysis.Analyzer{inspect.Analyzer, tables.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		column.Run(pass)
		chains := chain.All(pass)
		rank.Run(pass, chains)
		limit.Run(pass, chains)

		return nil, nil
	},
}
