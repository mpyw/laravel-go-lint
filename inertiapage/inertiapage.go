// Package inertiapage defines an analyzer that reports what fails an Inertia page
// each time that it renders, as a 500: a prop that is a function of a type that
// the framework doesn't call, such as func(r *web.Request) (Stats, error), a prop
// called head, which is the framework's own, and a title template that doesn't
// have %s once.
package inertiapage

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/web/prop"
	"github.com/mpyw/laravel-go-lint/internal/web/title"
)

// Analyzer reports the props and the title templates that no page can render.
var Analyzer = &analysis.Analyzer{
	Name:     "inertiapage",
	Doc:      "report an Inertia prop that is a function of a type that Laravel doesn't call, a prop called head, which would replace the page's head, and a title template without exactly one %s, which fail the page each time that it renders",
	URL:      "https://mpyw.github.io/laravel-go-lint/web/#inertiapage",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		prop.Run(pass)
		title.Run(pass)

		return nil, nil
	},
}
