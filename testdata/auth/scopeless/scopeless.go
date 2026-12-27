// Package scopeless holds routes with a check of a token's scopes that names none.
package scopeless

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func page(*web.Request) *web.Response { return web.Text("in") }

// Open are routes that every token gets in, whatever its scopes.
var Open = []func(route *routing.Router){
	func(route *routing.Router) {
		route.Get("/page", page).Middleware(auth.RequireScopes()) // want `^auth\.RequireScopes\(\) refuses no token, since it names no scope: name the scopes that a token needs$`
	},
	func(route *routing.Router) {
		route.Middleware((auth.RequireScopes())).Get("/page", page) // want `^auth\.RequireScopes\(\) refuses no token, since it names no scope: name the scopes that a token needs$`
	},
	func(route *routing.Router) {
		var stack web.Stack
		stack.Append(auth.RequireScopes()) // want `^auth\.RequireScopes\(\) refuses no token, since it names no scope: name the scopes that a token needs$`
		route.Middleware(stack...).Get("/page", page)
	},
}

// Beside are routes on which another check still refuses a token without the scope read.
var Beside = []func(route *routing.Router){
	func(route *routing.Router) {
		route.Middleware(auth.RequireScopes(), auth.RequireScopes("read")).Get("/page", page) // want `^auth\.RequireScopes\(\) refuses no token, since it names no scope: name the scopes that a token needs$`
	},
}

// Closed are routes that no token gets in, not one with every scope.
var Closed = []func(route *routing.Router){
	func(route *routing.Router) {
		route.Get("/page", page).Middleware(auth.RequireAnyScope()) // want `^auth\.RequireAnyScope\(\) refuses everyone, since it names no scope: name the scopes, any of which is enough$`
	},
	func(route *routing.Router) {
		var stack web.Stack
		stack.Prepend(auth.RequireAnyScope()) // want `^auth\.RequireAnyScope\(\) refuses everyone, since it names no scope: name the scopes, any of which is enough$`
		route.Middleware(stack...).Get("/page", page)
	},
}

// Named are routes that only a token with the scope read gets in, as the reports say.
var Named = []func(route *routing.Router){
	func(route *routing.Router) { route.Get("/page", page).Middleware(auth.RequireScopes("read")) },
	func(route *routing.Router) { route.Get("/page", page).Middleware(auth.RequireAnyScope("read", "all")) },
}

// Unsure are silent: Without compares types, so a check without a scope stands for each, and
// a list may hold scopes.
func Unsure(route *routing.Router, stack *web.Stack, names []string) {
	route.Get("/page", page).Without(auth.RequireScopes())
	stack.Remove(auth.RequireAnyScope())
	route.Middleware(auth.RequireScopes(names...), auth.Authenticate{}).Get("/page", page)
	route.Middleware(limited(), auth.Authenticate{}).Get("/other", page)
	none := auth.RequireScopes()
	route.Middleware(none)
}

func limited() web.Middleware { return auth.RequireScopes("read") }
