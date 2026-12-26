// Command worker is a second program of the application of command added. It imports the
// handlers, whose package it uses otherwise, and gives none of them a route. The analyzer is
// silent on every login.
package main

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/auth/social/logins"
)

func main() {
	app, err := laravel.New(laravel.Options{Jobs: []any{}, Routes: laravel.Routes{
		Bare: func(route *routing.Router, _ *config.Config) {
			route.Get("/up", func(*web.Request) *web.Response { return web.NoContent() })
		},
	}})
	_, _ = app, err
	_ = logins.Cases
}
