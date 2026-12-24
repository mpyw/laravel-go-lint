// Package start gives a router a prefix of names that isn't a constant. A call
// to a route under it doesn't tell of another prefix, so the other routes still
// count.
package start

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

func show(*web.Request) *web.Response { return web.NoContent() }

var area = "west."

// Routes registers routes under a prefix that a variable has.
func Routes(route *routing.Router, _ *config.Config) {
	route.Get("/doors/{door}", show).Name("doors")
	route.Name(area).Resource("rooms", routing.Resource{Index: show})
}

// Cases build a URL.
var Cases = []func(ctx context.Context) (string, error){
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "doors") // want `route "doors": missing the "door" parameter`
	},
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "west.rooms.index") },
}
