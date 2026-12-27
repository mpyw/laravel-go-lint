// Package unguarded is an application whose API routes have no authentication, and that has no
// personal access tokens.
package unguarded

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"example.com/app/auth/guards/people"
	"example.com/app/auth/lacking/calls"
)

// Options are those of the application.
func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{Web: Web, API: API, Bare: Bare},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(auth.Session[people.User]{})
		},
	}
}

// Web has the page of a login.
func Web(route *routing.Router, _ *config.Config) { route.Get("/", calls.Page) }

// API has no session.
func API(route *routing.Router, _ *config.Config) {
	route.Post("/issue", calls.Issue)
	route.Get("/list", calls.List)
	route.Post("/in", calls.SignIn)
	route.Prefix("/users").Group(func(route *routing.Router) {
		route.Post("/enter", calls.Enter)
		route.Get("/secret", calls.Page).Middleware(auth.RequirePassword{})
	})
}

// Bare has none either.
func Bare(route *routing.Router, _ *config.Config) { route.Post("/confirm", calls.Confirm) }

// Cases are the paths of the calls that fail, in the order of the reports.
var Cases = []string{"POST /api/issue", "POST /api/in", "POST /api/users/enter", "POST /confirm", "GET /api/users/secret"}
