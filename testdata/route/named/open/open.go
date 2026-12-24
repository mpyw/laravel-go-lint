// Package open has a route whose name isn't a constant, and routes in a helper
// that it gives a prefix of names. A call to one of them doesn't tell of
// another prefix, so the other routes still count.
package open

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

func show(*web.Request) *web.Response { return web.NoContent() }

var kind = "halls"

// Kinds registers routes that a variable names.
func Kinds(route *routing.Router, _ *config.Config) {
	route.Get("/gates/{gate}", show).Name("gates")
	route.Resource(kind, routing.Resource{Index: show})
	yard(route.Name("yard."))
}

// yard registers routes in no declared function.
var yard = func(route *routing.Router) {
	if kind != "" {
		route.Get("/yard/fences", show).Name("fences")
	}
	route.Get("/yard/gates", show).Name("old.gates")
}

// Cases build a URL.
var Cases = []func(ctx context.Context) (string, error){
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "gates") // want `route "gates": missing the "gate" parameter`
	},
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "halls.index") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "yard.fences") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "yard.old.gates") },
}
