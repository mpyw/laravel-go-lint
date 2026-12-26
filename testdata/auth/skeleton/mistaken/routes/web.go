// Package routes holds the routes of the application.
package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"example.com/app/auth/skeleton/mistaken/handlers/passwords"
	"example.com/app/auth/skeleton/mistaken/handlers/sessions"
	"example.com/app/auth/skeleton/mistaken/handlers/socials"
	"example.com/app/auth/skeleton/mistaken/handlers/welcome"
)

// Web are the pages that browsers visit.
func Web(route *routing.Router, _ *config.Config) {
	route.Get("/", welcome.Show).Name("home")
	route.Get("/auth/redirect", socials.Redirect)
	guests := route.Middleware(auth.RedirectIfAuthenticated{})
	guests.Get("/login", sessions.Create).Name("login")
	guests.Post("/login", sessions.Store)
	guests.Post("/reset-password", passwords.Reset)
	route.Middleware(auth.Authenticate{}).Post("/logout", sessions.Destroy)
}
