// Package validationform defines an analyzer that reports a mistake in how a
// form's struct is built, which panics on every request. The form is one that
// web.Request binds or validates, or that validation.Validate checks. The
// mistake is a validation.Sometimes that isn't the type of a struct's named
// field, such as []validation.Sometimes[string], a Rules method that validation
// can't call, such as Rules() []validation.Rule, or can't reach, as that of an
// unexported embedded struct, a JSON name that two fields of
// a struct have, or one with a dot, such as "address.city".
package validationform

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
	"github.com/mpyw/laravel-go-lint/internal/validation/form"
)

// Analyzer reports forms with a misplaced validation.Sometimes, a Rules method
// that can't be called or reached, or a JSON name that validation can't use.
var Analyzer = &analysis.Analyzer{
	Name:     "validationform",
	Doc:      "report a form's validation.Sometimes that isn't a struct field's type, its Rules method that can't be called or reached, or its JSON name that two fields have or that has a dot, which binding and validation panic on",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/validation/#validationform",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		// webform reports a problem that only web.Request panics on.
		entry.Run(pass, func(p *form.Problem) bool { return p.Web == "" })
		return nil, nil
	},
}
