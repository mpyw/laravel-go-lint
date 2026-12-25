// Package tenants holds a middleware that gives a request a parameter that no route has.
package tenants

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/route/handled"
)

func tenant(r *web.Request, next web.Next) *web.Response {
	r.SetPathValue("tenant", "first")

	return next(r)
}

// Cases read what the middleware sets.
var Cases = []handled.Case{
	{Get: "/orders", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			route.Middleware(web.MiddlewareFunc(tenant)).Get("/orders", func(r *web.Request) *web.Response {
				if r.PathValue("tenant") != "first" {
					return web.Abort(404)
				}

				return web.Text("first")
			})
		}}
	}},
}
