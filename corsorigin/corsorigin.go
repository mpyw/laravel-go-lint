// Package corsorigin defines an analyzer of the origins that a middleware.HandleCORS of
// go.laravel.com lets in. It reports one that lets every site call with the visitor's
// cookies, and a pattern of an origin that matches the origin of another site. No request
// fails for either, so the reports are in words of ours.
package corsorigin

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/app/cors"
)

// Analyzer reports a HandleCORS that lets other sites in.
var Analyzer = &analysis.Analyzer{
	Name:     "corsorigin",
	Doc:      "report a middleware.HandleCORS that lets every site call with the visitor's cookies, or whose pattern of an origin matches the origin of another site",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/middleware/#corsorigin",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		cors.Run(pass)

		return nil, nil
	},
}
