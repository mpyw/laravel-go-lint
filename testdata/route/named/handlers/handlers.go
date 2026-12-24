// Package handlers has the handlers of package routes, which imports it. So
// this package can't see the routes, and has no report. Those on its calls are
// at the routes. TestTheCallsBelowARouteFail holds them to the framework.
package handlers

import (
	"context"

	"go.laravel.com/urls"
	"go.laravel.com/web"

	"example.com/app/route/named/mail"
)

// Show answers a request.
func Show(*web.Request) *web.Response { return web.NoContent() }

// Cases build a URL of a route that package routes registers.
var Cases = append([]func(ctx context.Context) (string, error){
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "orders.show", "id", 1) },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "orders.show", "order", 1) },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "orders.show", 1) },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "api.items.show", "order", 1) },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "api.items.show") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "refunds.show") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "orders.index") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "staff.all.teams.index") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "staff.show") },
}, mail.Cases...)
