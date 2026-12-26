// Package searchmodel defines an analyzer that reports the values that a program
// lists in laravel.Options.Searchable and go.laravel.com/search refuses, so that
// laravel.New fails: a model with a wrong search tag, or with a method, such as
// SearchDocument, of another signature than the framework's, and a value that is no
// model, such as a pointer to one.
package searchmodel

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/model/tables"
	"github.com/mpyw/laravel-go-lint/internal/search/list"
)

// Analyzer reports searchable models that stop the boot.
var Analyzer = &analysis.Analyzer{
	Name:     "searchmodel",
	Doc:      "report models listed in laravel.Options.Searchable that stop the boot, for a wrong search tag, or for a method, such as SearchDocument, with a wrong signature, and values listed there that aren't models, such as a pointer to one",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/search/#searchmodel",
	Requires: []*analysis.Analyzer{inspect.Analyzer, tables.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		list.Run(pass)

		return nil, nil
	},
}
