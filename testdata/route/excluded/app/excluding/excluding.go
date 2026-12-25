// Package excluding builds the application. It has no report, since the program
// may give the application more.
package excluding

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"example.com/app/route/excluded/app/routes"
	"example.com/app/route/excluded/echo"
)

// Options builds the application's options.
func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web: routes.Web,
			Bare: func(route *routing.Router, _ *config.Config) {
				route.Put("/spoof", echo.Echo).Without(middleware.SpoofMethods{})
			},
		},
	}
}
