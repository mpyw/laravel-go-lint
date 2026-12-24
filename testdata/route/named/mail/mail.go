// Package mail builds URLs for the emails. Package routes imports it only
// through package handlers.
package mail

import (
	"context"

	"go.laravel.com/urls"
)

// Cases build a URL of a route that package routes registers.
var Cases = []func(ctx context.Context) (string, error){
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "orders.show") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "api.items.show", "item", 1) },
}
