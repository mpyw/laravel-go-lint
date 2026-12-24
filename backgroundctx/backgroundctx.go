// Package backgroundctx defines an analyzer that reports work that runs later, and
// runs a query or an HTTP request with a context that is over by then: that of the
// request that started it, which is canceled once the response is sent, or that of
// a transaction, which has ended.
package backgroundctx

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/app/ended"
	"github.com/mpyw/laravel-go-lint/internal/app/work"
)

// Analyzer reports work that uses the request, or the transaction, that it outlives
// in place of the context that it is given.
var Analyzer = &analysis.Analyzer{
	Name:     "backgroundctx",
	Doc:      "report work, given to (*web.Request).Background, laravel.Background, cache.Flexible, or (*web.Request).AfterResponse, that runs a query or an HTTP request with the request that started it, whose context is canceled once the response is sent, and work, given to laravel.Background or db.AfterCommit, that runs a query with the context of the transaction whose commit it waits for",
	URL:      "https://mpyw.github.io/laravel-go-lint/app/#backgroundctx",
	Requires: []*analysis.Analyzer{inspect.Analyzer, ended.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		work.Run(pass)

		return nil, nil
	},
}
