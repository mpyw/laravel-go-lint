package linkedpackage

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
)

// Unseen registers API routes. The application's APIPrefix is before their paths, which
// the package doesn't see, and may have the parameters, so they aren't read.
type Unseen struct{}

// Register gives the routes to Laravel.
func (Unseen) Register(app *laravel.Registrar) error {
	app.API(func(route *routing.Router, _ *config.Config) {
		route.Get("/verify-email", page).Name("verification.verify")
	})

	return nil
}
