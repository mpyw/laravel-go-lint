// Package shop registers its own routes and builds their URLs, as the package
// of a feature does.
package shop

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

// Routes registers the routes of the shop.
func Routes(route *routing.Router, cfg *config.Config) {
	route.Get("/shops/{shop}", func(*web.Request) *web.Response { return web.NoContent() }).Name("shops.show")
	if cfg.App.Name != "" {
		route.Name("admin.").Get("/admin/shops/{shop}", func(*web.Request) *web.Response { return web.NoContent() }).Name("old.shops.show")
	}
}

// Cases build a URL of the shop.
var Cases = []func(ctx context.Context) (string, error){
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "shops.show") // want `route "shops\.show": missing the "shop" parameter`
	},
	// The route may be this one, so it doesn't tell of a prefix of names.
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "admin.old.shops.show", "shop", 1) },
}
