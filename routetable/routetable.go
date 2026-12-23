// Package routetable defines an analyzer that reports the mistakes in the
// routes of a go.laravel.com/routing router that stop the application from
// booting. laravel.New compiles the routes with (*routing.Router).Handler,
// which returns an error for each route it rejects. Today it reports a
// constant path that the framework can't read, such as "/users/user-{id}",
// and a route that can't stand beside one that the same function registers
// before it, for its path or its name.
package routetable

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/route/clash"
	"github.com/mpyw/laravel-go-lint/internal/route/registration"
)

// Analyzer reports routes that the framework rejects when it boots.
var Analyzer = &analysis.Analyzer{
	Name:     "routetable",
	Doc:      "report go.laravel.com/routing routes that stop the application from booting: a constant path that the router can't read, such as /users/user-{id}, or one with a parameter twice, and two routes with one name, or that match the same requests",
	URL:      "https://mpyw.github.io/laravel-go-lint/routes/#what-it-reports",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		registration.Run(pass)
		clash.Run(pass)
		return nil, nil
	},
}
