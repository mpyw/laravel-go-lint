// Package backgroundctx defines an analyzer that reports background work that
// runs a query or an HTTP request with the request that started it. The request's
// context is canceled once the response is sent, and the work may still run then.
package backgroundctx

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/app/ended"
	"github.com/mpyw/laravel-go-lint/internal/app/work"
)

// Analyzer reports background work that uses the request in place of the context
// that it is given.
var Analyzer = &analysis.Analyzer{
	Name:     "backgroundctx",
	Doc:      "report background work, given to (*web.Request).Background, laravel.Background, or cache.Flexible, that runs a query or an HTTP request with the request that started it, whose context is canceled once the response is sent, in place of the context that the work is given",
	URL:      "https://mpyw.github.io/laravel-go-lint/app/#backgroundctx",
	Requires: []*analysis.Analyzer{inspect.Analyzer, ended.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		work.Run(pass)

		return nil, nil
	},
}
