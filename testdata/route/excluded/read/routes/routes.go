// Package routes leaves out a middleware that its application may add twice.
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
}
