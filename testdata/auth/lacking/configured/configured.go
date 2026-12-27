// Command configured reads from the configuration whether it has tokens. The analyzer is silent.
package main

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"

	"go.laravel.com/routing"

	"example.com/app/auth/guards/people"
	"example.com/app/auth/lacking/calls"
)

func main() {
	laravel.Run(laravel.Options{Routes: laravel.Routes{Web: pages, API: api}, Middleware: func(m *laravel.Middleware, cfg *config.Config) {
		m.Web.Append(auth.Session[people.User]{})
		m.Tokens = cfg.App.Debug
	}})
}

func pages(route *routing.Router, _ *config.Config) { route.Get("/", calls.Page) }

func api(route *routing.Router, _ *config.Config) {
	route.Post("/issue", calls.Issue)
	route.Post("/in", calls.SignIn)
	route.Get("/secret", calls.Page).Middleware(auth.RequirePassword{})
}
