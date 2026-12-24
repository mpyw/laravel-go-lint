// Package mounted gives the routes of package admin, and of those below it, a
// prefix of names.
package mounted

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/route/named/admin"
	"example.com/app/route/named/admin/condition"
	"example.com/app/route/named/admin/has"
	"example.com/app/route/named/admin/helper"
	"example.com/app/route/named/admin/resource"
)

// Web registers the routes of the site.
func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(*web.Request) *web.Response { return web.NoContent() }).Name("home")
	route.Get("/members", func(*web.Request) *web.Response { return web.NoContent() }).Name("members.index")
	admin.Routes(route.Prefix("/admin").Name("admin."), cfg)
	helper.Routes(route.Prefix("/wing").Name("wing."), cfg)
	resource.Routes(route.Prefix("/panel").Name("panel."), cfg)
	condition.Routes(route.Prefix("/desk").Name("desk."), cfg)
	has.Routes(route.Prefix("/lab").Name("lab."), cfg)
}
