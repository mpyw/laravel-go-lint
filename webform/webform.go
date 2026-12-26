// Package webform defines an analyzer that reports a form that a call of
// web.Request, such as r.Validate[StorePost](), panics on, on every request. The
// mistake is a field that input can't bind to, such as a func, or whose transform
// tag is wrong, an Authorize method that the framework would ignore or can't
// call, such as Authorize() error, one of a struct inside the form, or one of an
// embedded pointer that is nil, or a destination that isn't a pointer, such as
// r.BindInto(form). The framework panics on such a method so that no authorization
// check is skipped. It panics on none for r.Bind, which reads a form and never runs
// its Authorize method, so that is reported in our words, as is a Rules method that such a
// call never runs, and a struct tag of another library, such as validate.
package webform

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
	"github.com/mpyw/laravel-go-lint/internal/validation/form"
	"github.com/mpyw/laravel-go-lint/internal/web/destination"
	"github.com/mpyw/laravel-go-lint/internal/web/unasked"
	"github.com/mpyw/laravel-go-lint/internal/web/untagged"
)

// Analyzer reports forms with a field that web.Request can't bind input to, or
// an Authorize method that it can't call or never runs, and destinations that it can't
// fill.
var Analyzer = &analysis.Analyzer{
	Name:     "webform",
	Doc:      "report a form's field that input can't bind to or whose transform tag is wrong, its Authorize method that Laravel would ignore, can't call, or runs on nil, and a destination of BindInto and the like that isn't a non-nil pointer, which binding and validating a request panic on, and a form whose Authorize or Rules method Bind and JSON never run, and a validate, binding, form, or query tag of a form that Laravel doesn't read",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/web/#webform",
	Requires: []*analysis.Analyzer{inspect.Analyzer, unasked.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		destination.Run(pass)
		entry.Run(pass, func(p *form.Problem) bool { return p.Web != "" })
		unasked.Run(pass)
		untagged.Run(pass)

		return nil, nil
	},
}
