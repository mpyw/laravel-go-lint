// Package faked is imported only by a test of the command serving. The middleware that it
// moves is still left out in vain there, and its own Without has no report.
package faked

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"example.com/app/route/excluded/echo"
)

// Move moves a global middleware.
func Move(m *laravel.Middleware, _ *config.Config) { m.Web.Prepend(middleware.TrimStrings{}) }

// Register leaves another one out.
func Register(route *routing.Router) {
	route.Get("/proxies", echo.Echo).Without(middleware.HandleCORS{})
}
