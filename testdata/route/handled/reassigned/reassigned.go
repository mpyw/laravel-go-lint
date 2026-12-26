// Package reassigned sets the prefix of its API routes after it makes them, with the
// parameter that the handler reads. The analyzer is silent.
package reassigned

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Options sets the prefix.
func Options() laravel.Options {
	options := laravel.Options{Routes: laravel.Routes{API: func(route *routing.Router, _ *config.Config) {
		route.Get("/orders", func(r *web.Request) *web.Response { return web.Text(r.PathValue("tenant")) })
	}}}
	options.Routes.APIPrefix = "/{tenant}"

	return options
}
