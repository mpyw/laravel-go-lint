// Package literal holds exclusions and replacements of middleware that are
// functions.
package literal

import (
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Stamp is a middleware that is a function.
func Stamp(r *web.Request, next web.Next) *web.Response {
	return next(r).WithHeader("X-Stamp", "set")
}

// Standard is a middleware of net/http.
func Standard(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Stamp", "set")
		h.ServeHTTP(w, r)
	})
}

// Stamps makes middleware that all have one code.
func Stamps(value string) web.MiddlewareFunc {
	return func(r *web.Request, next web.Next) *web.Response {
		return next(r).WithHeader("X-Stamp", value)
	}
}

// Alias is another name of the type.
type Alias = web.MiddlewareFunc

func page(*web.Request) *web.Response { return web.Text("ok") }

// Routes are routes behind a middleware that each leaves out.
var Routes = []func(route *routing.Router){
	func(route *routing.Router) {
		route.Middleware(web.MiddlewareFunc(Stamp)).Get("/", page).Without(web.MiddlewareFunc( // want `Without excludes nothing here, since no middleware is this function literal: give it the function that you added as middleware`
			func(r *web.Request, next web.Next) *web.Response { return Stamp(r, next) }))
	},
	func(route *routing.Router) {
		route.Middleware(web.MiddlewareFunc(Stamp)).Without(Alias( // want `Without excludes nothing here, since no middleware is this function literal: give it the function that you added as middleware`
			func(r *web.Request, next web.Next) *web.Response { return next(r) })).Get("/", page)
	},
	func(route *routing.Router) {
		route.Middleware(web.WrapMiddleware(Standard)).Get("/", page).Without((web.WrapMiddleware( // want `Without excludes nothing here, since no middleware is this function literal: give it the function that you added as middleware`
			func(h http.Handler) http.Handler { return Standard(h) })))
	},
	func(route *routing.Router) {
		route.Middleware(web.MiddlewareFunc(Stamp)).Get("/", page).Without(web.MiddlewareFunc(Stamp))
	},
	func(route *routing.Router) {
		route.Middleware(web.WrapMiddleware(Standard)).Get("/", page).Without(web.WrapMiddleware(Standard))
	},
	func(route *routing.Router) {
		route.Middleware(Stamps("set")).Get("/", page).Without(Stamps("other"))
	},
	func(route *routing.Router) {
		skipped := web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response { return next(r).WithHeader("X-Stamp", "set") })
		route.Middleware(skipped).Get("/", page).Without(skipped)
	},
}

// Stacks are changes of a stack that holds Stamps("set").
var Stacks = []func(stack *web.Stack){
	func(stack *web.Stack) {
		stack.Remove(web.MiddlewareFunc( // want `Remove removes nothing here, since no middleware is this function literal: give it the function that you added as middleware`
			func(r *web.Request, next web.Next) *web.Response { return next(r) }))
	},
	func(stack *web.Stack) {
		stack.Replace(web.MiddlewareFunc( // want `^Replace replaces nothing here, since no middleware is this function literal: take the old one out with Remove, and add this one where its order is right$`
			func(r *web.Request, next web.Next) *web.Response { return next(r) }))
	},
	func(stack *web.Stack) {
		// What the report on Replace asks for.
		stack.Remove(Stamps("other"))
		stack.Append(web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response { return next(r) }))
	},
	func(stack *web.Stack) { stack.Remove(Stamps("other")) },
	func(stack *web.Stack) { stack.Replace(Stamps("other")) },
}

// Applications are changes of the stacks of an application, whose web stack
// holds Stamps("set").
var Applications = []func(m *laravel.Middleware){
	func(m *laravel.Middleware) {
		m.Remove(web.MiddlewareFunc( // want `Remove removes nothing here, since no middleware is this function literal: give it the function that you added as middleware`
			func(r *web.Request, next web.Next) *web.Response { return next(r) }))
	},
	func(m *laravel.Middleware) {
		m.Replace(web.MiddlewareFunc( // want `^Replace replaces nothing here, since no middleware is this function literal: take the old one out with Remove, and add this one where its order is right$`
			func(r *web.Request, next web.Next) *web.Response { return next(r) }))
	},
	func(m *laravel.Middleware) {
		m.Remove(Stamps("other"))
		m.Web.Prepend(web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response { return next(r) }))
	},
	func(m *laravel.Middleware) { m.Remove(Stamps("other")) },
	func(m *laravel.Middleware) { m.Replace(Stamps("other")) },
}
