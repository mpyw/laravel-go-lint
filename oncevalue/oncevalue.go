// Package oncevalue defines an analyzer that reports a function of laravel.Once or
// laravel.OnceFor that is called where it is made, as in laravel.Once(f)(ctx): each one
// has a memo of its own, so the value is computed on every call. The framework says
// nothing, so the report is in words of ours.
package oncevalue

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/app/once"
)

// Analyzer reports memoized functions that are thrown away after one call.
var Analyzer = &analysis.Analyzer{
	Name:     "oncevalue",
	Doc:      "report a laravel.Once or laravel.OnceFor whose function is called where it is made, such as laravel.Once(countUsers)(r), which computes the value on every call",
	URL:      "https://mpyw.github.io/laravel-go-lint/app/#oncevalue",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		once.Run(pass)

		return nil, nil
	},
}
