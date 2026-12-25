// Package webresponse defines an analyzer that reports the responses of
// go.laravel.com/web that are certain to be another than the handler meant.
// Today it reports web.Fail of a nil error.
package webresponse

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/buildssa"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/web/nilfail"
)

// Analyzer reports the responses that are certain to be a 500.
var Analyzer = &analysis.Analyzer{
	Name:     "webresponse",
	Doc:      "report web.Fail of an error that is certain to be nil, as in if err == nil { return web.Fail(err) }, which answers with a 500 that says that Fail was given nil",
	URL:      "https://mpyw.github.io/laravel-go-lint/web/#webresponse",
	Requires: []*analysis.Analyzer{inspect.Analyzer, buildssa.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		nilfail.Run(pass)

		return nil, nil
	},
}
