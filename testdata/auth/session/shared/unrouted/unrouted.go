// Command unrouted registers its routes only when it is debugged, and has handlers in no route.
package main

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"example.com/app/auth/session/shared/kernel"
)

func main() {
	laravel.Run(laravel.Options{Middleware: kernel.Middleware, Routes: laravel.Routes{Web: routes, Bare: bare}})
}

var bare func(*routing.Router, *config.Config)

func routes(route *routing.Router, cfg *config.Config) {
	if cfg.App.Debug {
		kernel.Routes(route, cfg)
	}
}
