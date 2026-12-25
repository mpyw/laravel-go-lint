// Package webresponse defines an analyzer that reports the responses of
// go.laravel.com/web that are certain to be another than the handler meant.
// Today it reports web.Fail of a nil error, a constant status of an error
// that the framework answers as a 500, and a failed response that a transaction commits.
package webresponse

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/buildssa"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/web/committed"
	"github.com/mpyw/laravel-go-lint/internal/web/nilfail"
	"github.com/mpyw/laravel-go-lint/internal/web/status"
)

// Analyzer reports the responses that are certain to be a 500.
var Analyzer = &analysis.Analyzer{
	Name:     "webresponse",
	Doc:      "report web.Fail of an error that is certain to be nil, as in if err == nil { return web.Fail(err) }, which answers with a 500 that says that Fail was given nil, and a constant status outside 400 to 599 given to web.Abort, web.Abortf, or web.Errorf, or returned by the StatusCode method of an error, which answers with a 500, and web.Fail of a failed write that a transaction commits with its earlier writes",
	URL:      "https://mpyw.github.io/laravel-go-lint/web/#webresponse",
	Requires: []*analysis.Analyzer{inspect.Analyzer, buildssa.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		nilfail.Run(pass)
		status.Run(pass)
		committed.Run(pass)

		return nil, nil
	},
}
