// Package scoped holds routes that leave out a check of a token's scopes.
package scoped

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func page(*web.Request) *web.Response { return web.Text("in") }

const write = "write"

// Lost are routes at /page that are meant to need the scope write, or one of some, and that
// need none.
var Lost = []func(route *routing.Router){
	func(route *routing.Router) {
		route.Middleware(auth.RequireScopes("read")).Group(func(route *routing.Router) {
			route.Get("/page", page).Without(auth.RequireScopes("read")).Middleware(auth.RequireScopes("write")) // want `^Without takes off auth\.RequireScopes\("write"\) too, since it leaves out every check of scopes, whatever it names: remove it, and register the route on a router without auth\.RequireScopes\("read"\)$`
		})
	},
	func(route *routing.Router) {
		route.Middleware(auth.RequireScopes("read"), auth.RequireAnyScope("write", "all")).Get("/page", page).Without(auth.RequireScopes("read")) // want `^Without takes off auth\.RequireAnyScope\("write", "all"\) too, since it leaves out every check of scopes, whatever it names: remove it, and register the route on a router without auth\.RequireScopes\("read"\)$`
	},
	func(route *routing.Router) {
		orders := route.Middleware(auth.RequireScopes(write))
		readers := orders.Prefix("").Middleware(auth.RequireScopes("read"))
		readers.Get("/page", page).Without(auth.RequireScopes("read")) // want `^Without takes off auth\.RequireScopes\(write\) too, since it leaves out every check of scopes, whatever it names: remove it, and register the route on a router without auth\.RequireScopes\("read"\)$`
	},
	func(route *routing.Router) {
		// All of two scopes aren't any of them.
		route.Get("/page", page).Middleware(auth.RequireScopes("write", "all")).Without(auth.RequireAnyScope("all", "write")) // want `^Without takes off auth\.RequireScopes\("write", "all"\) too, since it leaves out every check of scopes, whatever it names: remove it, and register the route on a router without auth\.RequireAnyScope\("all", "write"\)$`
	},
	func(route *routing.Router) {
		// The router may have the other one already.
		route.Get("/page", page).Middleware(auth.RequireScopes("write")).Without(auth.RequireScopes("read")) // want `^Without takes off auth\.RequireScopes\("write"\) too, since it leaves out every check of scopes, whatever it names: remove it, and register the route on a router without auth\.RequireScopes\("read"\)$`
	},
	func(route *routing.Router) {
		open := route.Without(auth.RequireScopes("read")) // want `^Without takes off auth\.RequireScopes\("write"\) too, since it leaves out every check of scopes, whatever it names: remove it, and register the route on a router without auth\.RequireScopes\("read"\)$`
		open.Middleware(auth.RequireScopes("write")).Get("/page", page)
		open.Middleware(auth.RequireScopes("write")).Get("/other", page)
	},
}

// Kept are routes that need the scope write, as the reports say.
var Kept = []func(route *routing.Router){
	func(route *routing.Router) {
		route.Middleware(auth.RequireScopes("read")).Group(func(route *routing.Router) { route.Get("/other", page) })
		route.Get("/page", page).Middleware(auth.RequireScopes("write"))
	},
}

// Meant are routes that need no scope, and say so.
var Meant = []func(route *routing.Router){
	func(route *routing.Router) {
		route.Middleware(auth.RequireScopes("read")).Get("/page", page).Without(auth.RequireScopes("read"))
	},
	func(route *routing.Router) {
		route.Middleware(auth.RequireScopes("read"), auth.RequireScopes("write")).Get("/page", page).Without(auth.RequireScopes("read"), auth.RequireScopes("write"))
	},
	func(route *routing.Router) {
		route.Middleware(auth.RequireScopes("read"), auth.RequireScopes("write")).Get("/page", page).Without(auth.RequireScopes())
	},
	// The order of the names says nothing, nor does a name that is there twice.
	func(route *routing.Router) {
		route.Middleware(auth.RequireScopes("read", "write")).Get("/page", page).Without(auth.RequireScopes("write", "read"))
	},
	func(route *routing.Router) {
		route.Get("/page", page).Middleware(auth.RequireAnyScope("read", "write", "read")).Without(auth.RequireAnyScope("write", "read"))
	},
	// All of one scope are any of it.
	func(route *routing.Router) {
		route.Get("/page", page).Middleware(auth.RequireScopes("read")).Without(auth.RequireAnyScope("read"))
	},
}

// Unsure are routes on which the analyzer is silent.
func Unsure(route *routing.Router, scope string, checks []web.Middleware) {
	// The names aren't those of any check that is there, so the Without may stand for each.
	route.Middleware(auth.RequireScopes("write")).Get("/a", page).Without(auth.RequireScopes("any"))
	// It may leave the other one out too, and name it.
	both := route.Middleware(auth.RequireScopes("read"), auth.RequireScopes("write"))
	both.Get("/a1", page).Without(auth.RequireScopes("read"), checks[0])
	both.Get("/a2", page).Without(auth.RequireScopes("read")).Without(checks...)
	// A name isn't a constant.
	route.Middleware(auth.RequireScopes("read"), auth.RequireScopes(scope)).Get("/b", page).Without(auth.RequireScopes("read"))
	// The other check isn't certain to be there.
	route.Middleware(checks...).Get("/c", page).Without(auth.RequireScopes("read"))
	read := route.Middleware(auth.RequireScopes("read"), auth.RequireScopes("write"))
	if scope == "" {
		read = route
	}
	read.Get("/d", page).Without(auth.RequireScopes("read"))
	kept := route.Get("/e", page).Middleware(auth.RequireScopes("write"))
	kept.Without(auth.RequireScopes("read"), auth.RequireScopes("write"))
	_, _ = register(read, page)
	// The router isn't a variable, and what the blank identifier takes is none.
	h := holder{route}
	_ = h.route
	h.route = route
	h.route.Get("/g", page).Without(auth.RequireScopes("read"))
	swapped, err := register(read, page)
	swapped = route.Get("/h", page).Middleware(auth.RequireScopes("write"))
	swapped, err = register(read, page)
	swapped.Without(auth.RequireScopes("read"))
	_ = err
}

type holder struct{ route *routing.Router }

func register(route *routing.Router, handler web.Handler) (*routing.Route, error) {
	found, err := route.Get("/f", handler).Without(auth.RequireScopes("read")), error(nil)

	return found, err
}
