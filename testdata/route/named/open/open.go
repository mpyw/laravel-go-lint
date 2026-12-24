// Package open has routes whose names have a start that isn't known here. A
// call to one of them doesn't tell that the router has a prefix of names, so
// the other routes still count.
package open

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

func show(*web.Request) *web.Response { return web.NoContent() }

var (
	area = "west."
	kind = "halls"
)

// Routes registers routes under a prefix that a variable has.
func Routes(route *routing.Router, _ *config.Config) {
	route.Get("/doors/{door}", show).Name("doors")
	route.Name(area).Resource("rooms", routing.Resource{Index: show})
	yard(route.Name("yard."))
}

// Kinds registers routes that a variable names.
func Kinds(route *routing.Router, _ *config.Config) {
	route.Get("/gates/{gate}", show).Name("gates")
	route.Resource(kind, routing.Resource{Index: show})
}

// yard registers routes in no declared function.
var yard = func(route *routing.Router) {
	if area != "" {
		route.Get("/yard/fences", show).Name("fences")
	}
	route.Get("/yard/gates", show).Name("old.gates")
}

// Cases build a URL.
var Cases = []func(ctx context.Context) (string, error){
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "doors") // want `route "doors": missing the "door" parameter`
	},
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "gates") // want `route "gates": missing the "gate" parameter`
	},
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "west.rooms.index") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "halls.index") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "yard.fences") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "yard.old.gates") },
}
