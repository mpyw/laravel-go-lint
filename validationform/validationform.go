// Package validationform defines an analyzer that reports a mistake in how a
// form's struct is built, which panics on every request: a
// validation.Sometimes that isn't the type of a struct's named field, such as
// []validation.Sometimes[string], in the type of a form that web.Request
// binds or that validation.Validate checks.
package validationform

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
)

// Analyzer reports forms with a misplaced validation.Sometimes.
var Analyzer = &analysis.Analyzer{
	Name:     "validationform",
	Doc:      "report a form's validation.Sometimes that isn't a struct field's type, which binding and validation panic on",
	URL:      "https://mpyw.github.io/laravel-go-lint/validation/#validationform",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		entry.Run(pass)
		return nil, nil
	},
}
