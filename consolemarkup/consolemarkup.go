// Package consolemarkup defines an analyzer that reports the tags of a constant text of
// Console.Markup that it prints as text, such as <info>, which Laravel's console knows,
// or <fg=grey>. The framework says nothing, so the report is in words of ours.
package consolemarkup

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/app/markup"
)

// Analyzer reports tags that Markup prints as text.
var Analyzer = &analysis.Analyzer{
	Name:     "consolemarkup",
	Doc:      "report tags that Console.Markup prints as text, since it doesn't know them, such as <info> or <fg=grey>",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/console/#consolemarkup",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		markup.Run(pass)

		return nil, nil
	},
}
