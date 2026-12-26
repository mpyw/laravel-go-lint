// Package signedlinks signs links to its routes, which nothing checks. The oracle
// builds each link of Cases, changes it, and follows it.
package signedlinks

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/routing"
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

func ok(*web.Request) *web.Response { return web.NoContent() }

// Routes registers the routes of the links.
func Routes(route *routing.Router) {
	route.Get("/unsubscribe/{user}", ok).Name("unsubscribe")
	route.Name("orders.").Group(func(orders *routing.Router) {
		orders.Get("/orders/{user}", ok).Name("show")
	})
}

// A Link builds a signed link for user 1.
type Link = func(ctx context.Context) (string, error)

// Cases are the links that the oracle builds, each in package main's reports.
var Cases = []Link{
	func(ctx context.Context) (string, error) {
		return urls.SignedRoute(ctx, "unsubscribe", "user", 1)
	},
	func(ctx context.Context) (string, error) {
		return urls.TemporarySignedRoute(ctx, "orders.show", time.Hour, "user", 1)
	},
	func(ctx context.Context) (string, error) {
		return urls.TemporarySignedRouteUntil(ctx, "unsubscribe", time.Now().Add(time.Hour), "user", 1)
	},
}

// Other links have no report: the name isn't a constant, or no route here has
// it, or the path isn't a route's name.
func Other(ctx context.Context, name string) {
	urls.SignedRoute(ctx, name, "user", 1)
	urls.SignedRoute(ctx, "admin.dashboard")
	urls.TemporarySignedURL(ctx, "/unsubscribe/1", time.Hour, nil)
	urls.SignedRoute(ctx, "account", "user", 1)
}

// Members registers a route that a guest can't reach, whatever the link says, so
// that a link to it has no report.
func Members(route *routing.Router) {
	route.Middleware(auth.Authenticate{}).Group(func(members *routing.Router) {
		members.Get("/account/{user}", ok).Name("account")
	})
}
