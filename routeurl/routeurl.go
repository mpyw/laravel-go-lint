// Package routeurl defines an analyzer that reports the URLs of named routes
// that go.laravel.com/urls can't build. urls.Route and the functions like it
// return an error, and the response that web.RedirectRoute makes becomes a
// 500. Today it reports parameters that can't be read as names and values in
// pairs, such as urls.Route(r, "posts.show", "post", 1, "tab"), and a call
// that leaves out a parameter that the route needs. It also reports, in our
// words, a signed link in a program that never verifies a signature.
package routeurl

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/route/named"
	"github.com/mpyw/laravel-go-lint/internal/route/params"
	"github.com/mpyw/laravel-go-lint/internal/route/signature"
)

// Analyzer reports the URLs of named routes that the framework can't build, and signed links
// that nothing checks.
var Analyzer = &analysis.Analyzer{
	Name:     "routeurl",
	Doc:      "report URLs of named routes that go.laravel.com/urls can't build: parameters of urls.Route, web.RedirectRoute, or a signed URL that aren't names and values in pairs, such as urls.Route(r, \"posts.show\", \"post\", 1, \"tab\"), or that lack one that the route needs, and a signed link to a route in a program that never verifies a signature, so that anyone changes the link",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/routes/#routeurl",
	Requires: []*analysis.Analyzer{inspect.Analyzer, named.Analyzer, signature.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		params.Run(pass)
		named.Run(pass)
		signature.Run(pass)
		return nil, nil
	},
}
