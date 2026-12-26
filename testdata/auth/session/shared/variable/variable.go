// Command variable has the guards of its routes in variables.
package main

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/auth/session/shared/kernel"
)

var byToken = auth.Via(func(*web.Request) (*kernel.Member, error) { return nil, nil })

func main() {
	laravel.Run(laravel.Options{
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Middleware(byToken).Get("/attempt", attempt)
		}},
		Middleware: kernel.Middleware,
	})
}

func attempt(r *web.Request) *web.Response {
	if err := auth.Attempt(r, "a", "b", false); err != nil {
		return web.Fail(err)
	}

	return web.Text("")
}
