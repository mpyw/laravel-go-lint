// Package routes leaves global middleware out of routes.
package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"example.com/app/route/excluded/echo"
)

// Web registers the routes.
func Web(route *routing.Router, _ *config.Config) {
	route.Get("/trim", echo.Echo).Without(middleware.TrimStrings{})
	route.Without(&middleware.ConvertEmptyStrings{}).Get("/empty", echo.Echo)
	route.Get("/headers", echo.Echo).Without(middleware.SecurityHeaders{})
	// These leave the web group's middleware out.
	route.Get("/session", echo.Echo).Without(middleware.StartSession{}, middleware.ValidateCSRFToken{})
}
