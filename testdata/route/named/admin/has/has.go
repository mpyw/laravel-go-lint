// Package has is as package admin, but only a call of urls.Has tells of the
// prefix.
package has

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
	route.Get("/reports", show).Name("reports")
	route.Get("/teams/{team}/members", show).Name("members.index")
}

// Cases build a URL of the site's own page.
var Cases = []func(ctx context.Context) (string, error){
	func(ctx context.Context) (string, error) {
		if !urls.Has(ctx, "lab.reports") {
			return "", nil
		}

		return urls.Route(ctx, "members.index")
	},
}
