// Package mall is another application with a route of package shop's name. The
// call of shop is reported there, so it isn't again here.
package mall

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/route/named/shop"
)

// Cases are those of package shop.
var Cases = shop.Cases

// Routes registers the routes of the mall.
func Routes(route *routing.Router, _ *config.Config) {
	route.Get("/malls/{mall}/shops/{shop}", func(*web.Request) *web.Response { return web.NoContent() }).Name("shops.show")
}
