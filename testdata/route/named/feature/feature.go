// Package feature imports package bootstrap, and package routes only through
// it.
package feature

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/urls"

	"example.com/app/route/named/bootstrap"
)

// Options are those of the application.
var Options func() laravel.Options = bootstrap.Options

// Cases build a URL of a route that package routes registers.
var Cases = []func(ctx context.Context) (string, error){
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "orders.show") // want `route "orders\.show": missing the "order" parameter`
	},
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "orders.show", "order", 1) },
}
