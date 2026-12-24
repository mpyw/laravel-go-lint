// Package twice has two applications, whose routes have the same names. A call
// may be of either, so a report must be true of both. The oracle runs each case
// with Site.
package twice

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

func show(*web.Request) *web.Response { return web.NoContent() }

// Tenants are the routes of an application whose paths start with a tenant.
var Tenants = laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
	route.Get("/{tenant}", show).Name("home")
	route.Get("/{tenant}/users/{user}", show).Name("users.show")
	route.Get("/{tenant}/stats", show).Name("stats")
	route.Get("/{tenant}/docs/{page}", show).Name("docs.page")
	route.Get("/{tenant}/photos/{photo}", show).Name("photos.show")
	route.Get("/{tenant}/profile/edit", show).Name("profile.edit")
	route.Get("/{tenant}/old", show).Name("old.list")
}}

// Site are the routes of the other.
var Site = laravel.Routes{site, nil, "", nil, "", nil}

func site(route *routing.Router, cfg *config.Config) {
	route.Get("/", show).Name("home")
	route.Get("/users/{user}", show).Name("users.show")
	if cfg.App.Name != "" {
		route.Get("/stats", show).Name("stats")
		route.Name("old.").Get("/old", show).Name("list")
	}
	pages(route.Name("docs."))
	route.Resource("photos", routing.Resource{Show: show})
	route.Singleton("/profile/", routing.Singleton{Edit: show})
}

func pages(route *routing.Router) {
	route.Get("/docs", show).Name("page")
}

// Cases build a URL of a route that both have.
var Cases = []func(ctx context.Context) (string, error){
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "home") },
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "users.show") // want `route "users\.show": missing the "user" parameter`
	},
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "stats") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "docs.page") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "photos.show", "photo", 1) },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "profile.edit") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "old.list") },
}
