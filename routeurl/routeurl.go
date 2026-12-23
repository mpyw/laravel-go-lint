// Package routeurl defines an analyzer that reports the URLs of named routes
// that go.laravel.com/urls can't build. urls.Route and the functions like it
// return an error, and the response that web.RedirectRoute makes becomes a
// 500. Today it reports parameters that can't be read as names and values in
// pairs, such as urls.Route(r, "posts.show", "post", 1, "tab").
package routeurl

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/route/params"
)

// Analyzer reports the URLs of named routes that the framework can't build.
var Analyzer = &analysis.Analyzer{
	Name:     "routeurl",
	Doc:      "report URLs of named routes that go.laravel.com/urls can't build: parameters of urls.Route, web.RedirectRoute, or a signed URL that aren't names and values in pairs, such as urls.Route(r, \"posts.show\", \"post\", 1, \"tab\")",
	URL:      "https://mpyw.github.io/laravel-go-lint/routes/#urls-of-named-routes",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		params.Run(pass)
		return nil, nil
	},
}
