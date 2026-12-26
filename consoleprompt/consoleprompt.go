// Package consoleprompt defines an analyzer that reports the prompts of
// go.laravel.com/console that return an error before they ask, each time, since
// a default or a check that they are given isn't of their answer's type.
package consoleprompt

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/app/prompt"
)

// Analyzer reports prompts that fail for the options that they are given.
var Analyzer = &analysis.Analyzer{
	Name:     "consoleprompt",
	Doc:      "report prompts of a console command that fail each time, before they ask: a console.Default, console.Defaults, or console.Validate of another type than the answer, such as c.Ask(ctx, \"Port?\", console.Default(8080)), and a default of c.Search",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/console/#consoleprompt",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		prompt.Run(pass)

		return nil, nil
	},
}
