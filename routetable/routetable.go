// Package routetable defines an analyzer that reports the mistakes in the
// routes of a go.laravel.com/routing router that stop the application from
// booting. laravel.New compiles the routes with (*routing.Router).Handler,
// which returns an error for each route it rejects. Today it reports a
// constant path that the framework can't read, such as "/users/user-{id}",
// a constraint on a parameter that the route is certain to lack, and a route
// that can't stand beside one that the same function registers before it, for
// its path or its name. It also reports a pattern of routing.Matches that
// doesn't compile, which panics before the routes are compiled.
//
// It reports too a route that auth's emails link to and that lacks a parameter that the
// links fill, such as {token} for password.reset, which laravel.New refuses.
//
// Four checks are of routes that boot: a second Fallback for the same paths,
// which never answers, a routing.In without values, which accepts no
// parameter, a handler that reads a parameter that none
// of its routes has, such as model.FromRoute[Order](r) on /orders/{id}, and a
// route of a group that is registered on the router outside it, so that it has
// none of the group's middleware, prefix, and domain.
package routetable

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/route/clash"
	"github.com/mpyw/laravel-go-lint/internal/route/constraint"
	"github.com/mpyw/laravel-go-lint/internal/route/handler"
	"github.com/mpyw/laravel-go-lint/internal/route/named"
	"github.com/mpyw/laravel-go-lint/internal/route/outside"
	"github.com/mpyw/laravel-go-lint/internal/route/registration"
	"github.com/mpyw/laravel-go-lint/internal/route/table"
)

// Analyzer reports routes that the framework rejects when it boots, handlers that read a
// parameter that their routes lack, and routes that a group's function registers outside its
// group.
var Analyzer = &analysis.Analyzer{
	Name:     "routetable",
	Doc:      "report go.laravel.com/routing routes that stop the application from booting: a constant path that the router can't read, such as /users/user-{id}, or one with a parameter twice, a Where on a parameter that the route is certain to lack, such as {user}, a pattern of routing.Matches that doesn't compile, and two routes with one name, or that match the same requests. Report also a second Fallback for the same paths, which never answers, a routing.In without values in a Where, which accepts nothing, and a handler that reads a parameter that none of its routes has, such as model.FromRoute[Order](r) on /orders/{id}, and a route that the function of a Group registers on a router outside the group, so that it has none of the group's middleware, prefix, and domain, and the routes named password.reset and verification.verify that lack a parameter that auth's emails fill, such as {token}",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/routes/#routetable",
	Requires: []*analysis.Analyzer{inspect.Analyzer, handler.Analyzer, named.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		registration.Run(pass)
		registered := table.Of(pass)
		constraint.Run(pass, registered.Whole)
		clash.Run(pass, registered.Tables)
		clash.Unanswered(pass, registered.Unanswered)
		handler.Run(pass)
		outside.Run(pass)
		named.RunPages(pass)
		return nil, nil
	},
}
