// Package inplace holds the cases of a router that is changed in place, through
// its pointer. The analyzer reads no routes in a package that does so, which
// is why they aren't in package table. The oracle runs them with its cases.
package inplace

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/route/table"
)

func home(*web.Request) *web.Response { return web.NoContent() }

func enter(route *routing.Router) { *route = *route.Prefix("/admin").Name("admin.") }

// Fine are the cases that the framework accepts.
var Fine = []table.Case{
	func(route *routing.Router) {
		route.Get("/", home).Name("index")
		*route = *route.Prefix("/admin").Name("admin.")
		route.Get("/", home).Name("index")
	},
	func(route *routing.Router) {
		same := route
		route.Get("/", home).Name("index")
		enter(same)
		route.Get("/", home).Name("index")
	},
}
