// Package excluding builds the application.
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
	return laravel.Options{ // want `Without, in the call at example.com/app/route/excluded/app/routes/routes.go:14, excludes no middleware.TrimStrings, since Laravel runs it on every request before it chooses a route: remove it from that call` `Without, in the call at example.com/app/route/excluded/app/routes/routes.go:15, excludes no middleware.ConvertEmptyStrings, since` `Without, in the call at example.com/app/route/excluded/app/routes/routes.go:16, excludes no middleware.SecurityHeaders, since`
		Routes: laravel.Routes{
			Web: routes.Web,
			Bare: func(route *routing.Router, _ *config.Config) {
				route.Put("/spoof", echo.Echo).Without(middleware.SpoofMethods{}) // want `Without excludes no middleware.SpoofMethods, since Laravel runs it on every request before it chooses a route: remove it from Without`
			},
		},
	}
}
