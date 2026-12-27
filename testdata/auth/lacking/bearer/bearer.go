// Package bearer is an application whose API routes take the personal access tokens of a user.
package bearer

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
	return laravel.Options{Routes: laravel.Routes{Web: Web, API: API}, Middleware: Middleware}
}

// Middleware turns the tokens on.
func Middleware(m *laravel.Middleware, _ *config.Config) {
	m.Web.Append(auth.Session[people.User]{})
	m.Tokens = true
}

// Web has the tokens of an admin, who has none.
func Web(route *routing.Router, _ *config.Config) {
	route.Post("/issue", calls.IssueAdmin)
	route.Get("/list", calls.ListAdmin)
	route.Get("/find", calls.FindAdmin)
	route.Post("/revoke", calls.RevokeAdmin)
	route.Post("/token", calls.Issue)
}

// API has no session.
func API(route *routing.Router, _ *config.Config) {
	route.Post("/in", calls.SignInSlowly)
	route.Post("/enter", calls.EnterSafely)
	route.Post("/out", calls.SignOut)
	guarded := route.Middleware(auth.Authenticate{}, auth.RequirePassword{})
	guarded.Get("/secret", calls.Page)
}

// Cases are the paths of the calls that fail, in the order of the reports.
var Cases = []string{"GET /api/secret", "POST /issue", "GET /list", "GET /find", "POST /revoke", "POST /api/in", "POST /api/enter", "POST /api/out"}
