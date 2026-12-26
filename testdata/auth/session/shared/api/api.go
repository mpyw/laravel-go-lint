// Command api has a provider that can't store a verification, and no route that asks for one.
package main

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/auth/session/shared/kernel"
)

func main() {
	laravel.Run(laravel.Options{
		Users:  []laravel.UserProvider{laravel.Users[kernel.Member](kernel.Members{})},
		Routes: laravel.Routes{API: routes},
	})
}

func routes(route *routing.Router, _ *config.Config) {
	route.Get("/version", func(*web.Request) *web.Response { return web.Text(kernel.Version) })
}
