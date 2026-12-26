// Package droppedresult defines an analyzer that reports the calls that have
// no effect because their result is dropped. The methods of a query, a router, a
// client, and the like return a changed copy and leave the value they are called on as
// it was, and web.JSON and queue.Release only make what a function has to return. The
// framework gives no message. The dropped refusals, such as web.Abort, are authresult's.
// It also reports a function of laravel.Once or laravel.OnceFor that is called where it is
// made, as in laravel.Once(f)(ctx). Each one has a memo of its own, so dropping the function
// drops the memo, and the value is computed on every call.
package droppedresult

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/app/once"
	"github.com/mpyw/laravel-go-lint/internal/route/builder"
)

// Analyzer reports the dropped results of functions that return a changed
// copy, and the memoized functions that are thrown away after one call.
var Analyzer = &analysis.Analyzer{
	Name:     "droppedresult",
	Doc:      "report calls that have no effect because what they return is dropped, such as q.Where(\"active\", \"=\", true) or queue.Release(delay) as a statement of its own, after which the query has no condition and the job counts as done, and a laravel.Once or laravel.OnceFor whose function is called where it is made, such as laravel.Once(countUsers)(r), which computes the value on every call",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/dropped-results/#droppedresult",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		builder.Run(pass)
		once.Run(pass)

		return nil, nil
	},
}
