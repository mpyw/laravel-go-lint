// Package backgroundctx defines an analyzer that reports work that runs later, and
// runs a query or an HTTP request with a context that is over by then: that of the
// request that started it, which is canceled once the response is sent, that of a
// transaction, which has ended, or one that the function around it cancels. It reports
// a stream of go.laravel.com/ai that is answered with such a context too, since the
// run starts after the handler has returned.
package backgroundctx

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/app/ended"
	"github.com/mpyw/laravel-go-lint/internal/app/work"
)

// Analyzer reports work that uses the request, the transaction, or the context that it outlives
// in place of the context that it is given.
var Analyzer = &analysis.Analyzer{
	Name:     "backgroundctx",
	Doc:      "report work, given to (*web.Request).Background, laravel.Background, cache.Flexible, or (*web.Request).AfterResponse, that runs a query or an HTTP request with the request that started it, whose context is canceled once the response is sent, work, given to laravel.Background, db.AfterCommit, laravel.OnFinish, or a function that makes or sends a response, such as web.Stream, that runs a query with the context of a transaction that has ended by then, work that uses a context after its defer cancel(), and a stream of an ai agent that is returned as a response, with a context that the function cancels",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/background-work/#backgroundctx",
	Requires: []*analysis.Analyzer{inspect.Analyzer, ended.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		work.Run(pass)

		return nil, nil
	},
}
