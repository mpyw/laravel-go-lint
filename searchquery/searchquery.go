// Package searchquery defines an analyzer that reports the searches of
// go.laravel.com/search that fail each time they run, since they filter or sort by a
// column that the model's search tags don't allow.
package searchquery

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/model/tables"
	"github.com/mpyw/laravel-go-lint/internal/search/column"
)

// Analyzer reports searches that fail each time they run.
var Analyzer = &analysis.Analyzer{
	Name:     "searchquery",
	Doc:      "report searches that filter or sort by a column that isn't tagged filterable or sortable, or that the model doesn't have, which fail each time they run",
	URL:      "https://mpyw.github.io/laravel-go-lint/search/#searchquery",
	Requires: []*analysis.Analyzer{inspect.Analyzer, tables.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		column.Run(pass)

		return nil, nil
	},
}
