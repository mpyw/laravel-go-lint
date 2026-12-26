// Package numeric defines an analyzer of go.laravel.com/numeric. It reports a
// constant text that is no decimal number, such as "1,000.00", given to MustParse,
// which panics, or to Parse, which returns an error. It also reports the code that
// compares two decimals with ==, which is false for most equal amounts.
package numeric

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/infra/decimal"
	"github.com/mpyw/laravel-go-lint/internal/infra/equality"
)

// Analyzer reports the constant texts that are no decimal number, and the comparisons
// that take two equal amounts for different ones.
var Analyzer = &analysis.Analyzer{
	Name:     "numeric",
	Doc:      "report a constant text that numeric.MustParse and numeric.Parse can't read as a decimal number, and a comparison of two decimals with ==",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/numbers/#numeric",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		decimal.Run(pass)
		equality.Run(pass)

		return nil, nil
	},
}
