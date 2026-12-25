// Package bootstrap moves a global middleware to the web group.
package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"

	"example.com/app/route/excluded/moved/routes"
)

// Options builds the application's options.
func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{Web: routes.Web},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Global.Remove(middleware.TrimStrings{})
			m.Web.Prepend(middleware.TrimStrings{})
		},
	}
}
