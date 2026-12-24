// Package mounted gives the routes of package admin a prefix of names.
package mounted

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/route/named/admin"
)

// Web registers the routes of the site.
func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(*web.Request) *web.Response { return web.NoContent() }).Name("home")
	admin.Routes(route.Prefix("/admin").Name("admin."), cfg)
}
