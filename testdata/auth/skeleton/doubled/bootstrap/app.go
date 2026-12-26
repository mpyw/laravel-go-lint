// Package bootstrap configures the application.
package bootstrap

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"

	"example.com/app/auth/skeleton/right/models"
	"example.com/app/auth/skeleton/right/routes"
)

// Options is the application, for main and for the tests.
func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{API: routes.API, Health: "/up"},
		Users: []laravel.UserProvider{
			laravel.Users[models.Client](models.Clients{}),
			laravel.Users[models.Client](auth.ModelUsers[models.Client]{}), // want `Options\.Users has two for models\.Client, models\.Clients and auth\.ModelUsers\[example\.com/app/auth/skeleton/right/models\.Client\]: keep one`
		},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(auth.Session[models.Client]{}) // want `auth\.Session\[models\.Client\] logs no one in on m\.Web, since auth\.Session\[models\.User\] runs after it and takes its place: keep one of them`
			m.Web.Append(auth.Session[models.User]{})
		},
	}
}
