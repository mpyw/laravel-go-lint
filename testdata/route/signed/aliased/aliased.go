// Command aliased checks a signed link through an interface that gives the URL another name.
package main

import (
	"context"
	"net/url"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

// URL is a URL.
type URL = url.URL

// Verifier checks a signature.
type Verifier interface{ Verify(u *URL) bool }

var verifier Verifier

func show(r *web.Request) *web.Response {
	if !verifier.Verify(r.URL) {
		return web.Abort(403)
	}

	return web.NoContent()
}

func routes(route *routing.Router, _ *config.Config) {
	route.Get("/unsubscribe/{user}", show).Name("aliased.unsubscribe")
}

func link(ctx context.Context) (string, error) {
	return urls.SignedRoute(ctx, "aliased.unsubscribe", "user", 1)
}

func main() {
	_ = laravel.Options{Routes: laravel.Routes{Web: routes}}
	_ = link
}
