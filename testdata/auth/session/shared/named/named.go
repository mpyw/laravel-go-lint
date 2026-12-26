// Command named changes the guard before it appends it.
package main

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/auth/session/shared/kernel"
)

func main() {
	laravel.Run(laravel.Options{
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/attempt", attempt)
		}},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			guard := auth.Session[kernel.Member]{}
			guard.Username = "handle"
			m.Web.Append(guard)
		},
	})
}

func attempt(r *web.Request) *web.Response {
	if err := auth.Attempt(r, "a", "b", false); err != nil {
		return web.Fail(err)
	}

	return web.Text("")
}
