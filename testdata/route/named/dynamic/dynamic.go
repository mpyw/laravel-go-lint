// Package dynamic has an application whose routes' names aren't all constants,
// so any of them may have the name that a call gives.
package dynamic

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

func show(*web.Request) *web.Response { return web.NoContent() }

// Shops are the routes of an application.
var Shops = laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
	route.Get("/shops/{shop}/orders/{order}", show).Name("orders.show")
}}

// Site are the routes of another, by path.
var Site = laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
	for path, name := range map[string]string{"/orders": "orders.show"} {
		route.Get(path, show).Name(name)
	}
}}

// Cases build a URL. The oracle runs each with Site.
var Cases = []func(ctx context.Context) (string, error){
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "orders.show") },
}
