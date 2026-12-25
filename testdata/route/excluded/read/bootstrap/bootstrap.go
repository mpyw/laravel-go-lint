// Package bootstrap gives the global stack's middleware to the web group.
package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"

	"example.com/app/route/excluded/read/routes"
)

// Options builds the application's options.
func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{Web: routes.Web},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web = append(m.Web, m.Global[4])
		},
	}
}
