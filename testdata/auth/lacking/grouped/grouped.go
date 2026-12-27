// Command grouped starts a session on the API routes itself. The analyzer is silent.
package main

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"example.com/app/auth/guards/people"
	"example.com/app/auth/lacking/calls"
)

func main() {
	laravel.Run(laravel.Options{Routes: laravel.Routes{Web: pages, API: api}, Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(auth.Session[people.User]{})

	}})
}

func pages(route *routing.Router, _ *config.Config) { route.Get("/", calls.Page) }

func api(route *routing.Router, _ *config.Config) {
	route = route.Middleware(middleware.EncryptCookies{}, middleware.StartSession{}, auth.Session[people.User]{})
	route.Post("/in", calls.SignIn)
	route.Get("/secret", calls.Page).Middleware(auth.RequirePassword{})
}
