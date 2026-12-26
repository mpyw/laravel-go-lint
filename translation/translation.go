// Package translation defines an analyzer that reports a text given to lang.Get or
// lang.Choice with a placeholder that no name fills, so that the page or the email
// shows it as written. The framework says nothing, so the words are ours.
package translation

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/localization/placeholder"
)

// Analyzer reports the placeholders of translated texts that no name fills.
var Analyzer = &analysis.Analyzer{
	Name:     "translation",
	Doc:      "report a text of lang.Get or lang.Choice with a placeholder that no name fills, while a name that is given fills nothing, such as lang.Get(ctx, \"Welcome, :name!\", \"user\", name)",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/localization/#translation",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		placeholder.Run(pass)

		return nil, nil
	},
}
