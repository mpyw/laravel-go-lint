// Package validationform defines an analyzer that reports a mistake in how a
// form's struct is built, which panics on every request. The form is one that
// web.Request binds or validates, or that validation.Validate checks. The
// mistake is a validation.Sometimes that isn't the type of a struct's named
// field, such as []validation.Sometimes[string], or a Rules method that
// validation can't call, such as Rules() []validation.Rule.
package validationform

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
)

// Analyzer reports forms with a misplaced validation.Sometimes, or a Rules
// method that can't be called.
var Analyzer = &analysis.Analyzer{
	Name:     "validationform",
	Doc:      "report a form's validation.Sometimes that isn't a struct field's type, or its Rules method that can't be called, which binding and validation panic on",
	URL:      "https://mpyw.github.io/laravel-go-lint/validation/#validationform",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		entry.Run(pass)
		return nil, nil
	},
}
