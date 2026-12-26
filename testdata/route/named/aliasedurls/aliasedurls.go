// Package aliasedurls builds the URLs of routes that functions register whose parameters have
// other names of their types.
package aliasedurls

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

type (
	Router = routing.Router
	Config = config.Config
)

func show(*web.Request) *web.Response { return web.NoContent() }

// Web registers the first.
func Web(route *Router, _ *config.Config) { route.Get("/posts/{post}", show).Name("aliased.post") }

// API registers the second.
func API(route *routing.Router, _ *Config) { route.Get("/notes/{note}", show).Name("aliased.note") }

// Post leaves out the parameter.
func Post(ctx context.Context) (string, error) {
	return urls.Route(ctx, "aliased.post") // want `^route "aliased\.post": missing the "post" parameter$`
}

// Note does too.
func Note(ctx context.Context) (string, error) {
	return urls.Route(ctx, "aliased.note") // want `^route "aliased\.note": missing the "note" parameter$`
}
