// Package builderresult defines an analyzer that reports the calls that have
// no effect because their result is dropped. The methods of a query, a router, a
// client, and the like return a changed copy and leave the value they are called on as
// it was, and web.JSON and queue.Release only make what a function has to return. The
// framework gives no message. The dropped refusals, such as web.Abort, are authresult's.
package builderresult

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/route/builder"
)

// Analyzer reports the dropped results of functions that return a changed
// copy.
var Analyzer = &analysis.Analyzer{
	Name:     "builderresult",
	Doc:      "report calls that have no effect because what they return is dropped, such as q.Where(\"active\", \"=\", true) or queue.Release(delay) as a statement of its own, after which the query has no condition and the job counts as done",
	URL:      "https://mpyw.github.io/laravel-go-lint/routes/#builderresult",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		builder.Run(pass)
		return nil, nil
	},
}
