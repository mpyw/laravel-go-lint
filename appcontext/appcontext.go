// Package appcontext defines an analyzer that reports the calls of
// go.laravel.com's functions whose context has no application, such as
// config.From(context.Background()) or model.Query[User]().First(t.Context()).
// Such a call panics each time it runs. The context of a ViewFuncs has none while the
// application starts, and laravel.CallSeeder needs that of a seeding run.
package appcontext

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/appcontext/entry"
)

// Analyzer reports contexts without the application that a function needs.
var Analyzer = &analysis.Analyzer{
	Name:     "appcontext",
	Doc:      "report context.Background(), context.TODO(), and a test's t.Context() where a function needs the context of an application, as in queue.Dispatch(context.Background(), job), which panics on every call, and a call on the context of a ViewFuncs, which has none while the application starts",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/app-context/#appcontext",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		entry.Run(pass)
		return nil, nil
	},
}
