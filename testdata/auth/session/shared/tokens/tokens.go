// Command tokens logs in with tokens on the routes that attempt a login.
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
	laravel.Run(laravel.Options{Middleware: kernel.Middleware, Routes: laravel.Routes{Web: routes}})
}

func routes(route *routing.Router, _ *config.Config) {
	route.Middleware(auth.Via(user)).Get("/attempt", func(r *web.Request) *web.Response {
		if err := auth.Attempt(r, "a", "b", false); err != nil {
			return web.Fail(err)
		}

		return web.Text("")
	})
}

func user(*web.Request) (*kernel.Member, error) { return nil, nil }
