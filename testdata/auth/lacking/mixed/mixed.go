// Command mixed has personal access tokens, a guard of its own, and a session of its own on
// some API routes.
package main

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/session"
	"go.laravel.com/web"

	"example.com/app/auth/guards/people"
	"example.com/app/auth/lacking/calls"
)

func main() {
	laravel.Run(laravel.Options{Routes: laravel.Routes{API: api}, Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(auth.Session[people.User]{})
		m.Tokens = true
	}})
}

func api(route *routing.Router, _ *config.Config) {
	admins := route.Middleware(auth.Via(func(*web.Request) (*people.Admin, error) { return &people.Admin{ID: 1}, nil }))
	admins.Post("/out", func(r *web.Request) *web.Response {
		if err := auth.Logout(r); err != nil { // want `Logout needs a session, but this request uses a request guard or auth\.WithUser instead of auth\.Session(?<hint> \(only the routes of Routes\.Web have auth\.Session: register it there\))$`
			return web.Fail(err)
		}

		return web.Text("out")
	})

	// The guard of an admin says something else when a user logs in. The analyzer is silent.
	admins.Post("/enter", calls.Enter)
	// The route has a session, without a password. The analyzer is silent.
	route.Middleware(web.MiddlewareFunc(start), auth.RequirePassword{}).Get("/secret", calls.Page)
}

func start(r *web.Request, next web.Next) *web.Response {
	r.SetSession(session.New("", nil))

	return next(r)
}
