// Package admin has routes of the shape that Laravel takes, but package mounted
// gives them a router with a prefix of names, which this package can't see. Its
// call to admin.users.index tells: no known route has the name, and the end of
// it is one of these.
package admin

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

func show(*web.Request) *web.Response { return web.NoContent() }

// Routes registers the routes of the admin area.
func Routes(route *routing.Router, _ *config.Config) {
	route.Get("/users", show).Name("users.index")
	route.Get("/{team}/home", show).Name("home")
}

// Cases build a URL of the admin area, and one of the home page of the site.
var Cases = []func(ctx context.Context) (string, error){
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "admin.users.index") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "home") },
}
