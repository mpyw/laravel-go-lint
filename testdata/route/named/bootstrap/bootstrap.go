// Package bootstrap gives the functions of package routes to Laravel, so the
// names of their routes are known here and in the packages that import it.
package bootstrap

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/urls"

	"example.com/app/route/named/routes"
)

// Options are those of the application.
func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{Web: routes.Web, API: routes.API, Bare: routes.Staff, Health: "/up"},
	}
}

// Cases build a URL of a route that package routes registers.
var Cases = []func(ctx context.Context) (string, error){
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "orders.show") // want `route "orders\.show": missing the "order" parameter`
	},
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "api.items.show", "order", 1) // want `route "api\.items\.show": missing the "item" parameter`
	},
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "orders.show", "order", 1) },
}
