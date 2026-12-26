// Package linkedpackage registers the pages that auth's emails link to in a package of an
// application.
package linkedpackage

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func page(*web.Request) *web.Response { return web.NoContent() }

// Package registers its routes on the application's.
type Package struct{}

// Register gives the routes to Laravel.
func (Package) Register(app *laravel.Registrar) error {
	app.Web(func(route *routing.Router, _ *config.Config) {
		route.Get("/reset-password", page).Name("password.reset") // want `the route named password\.reset is /reset-password, so password reset links can't fill its \{token\} parameter: give it a path such as /reset-password/\{token\}`
	})

	return nil
}
