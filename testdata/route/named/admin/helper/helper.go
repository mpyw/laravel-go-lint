// Package helper is as package admin, but the route that tells of the prefix is
// one of a function that Routes calls.
package helper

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
	teams(route)
	route.Get("/teams/{team}/members", show).Name("members.index")
}

func teams(route *routing.Router) {
	route.Get("/teams", show).Name("teams.index")
}

// Cases build a URL of the admin area, and one of the site's own page.
var Cases = []func(ctx context.Context) (string, error){
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "wing.teams.index") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "members.index") },
}
