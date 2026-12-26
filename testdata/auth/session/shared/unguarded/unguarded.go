// Command unguarded leaves the guard out of a route, so no call there reaches it.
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
		Middleware: kernel.Middleware,
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Get("/attempt", attempt).Without(auth.Session[kernel.Member]{})
		}},
	})
}

func attempt(r *web.Request) *web.Response {
	if err := auth.Attempt(r, "a", "b", false); err != nil {
		return web.Fail(err)
	}
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.Text("")
}
