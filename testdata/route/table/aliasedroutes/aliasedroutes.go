// Package aliasedroutes registers routes where the types of the framework have other names.
package aliasedroutes

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

type (
	Router   = routing.Router
	Request  = web.Request
	Response = web.Response
)

func show(*web.Request) *web.Response { return web.NoContent() }

// Names gives a name to two routes.
func Names(route *Router) {
	route.Get("/a", show).Name("a")
	route.Get("/b", show).Name("a") // want `^the name "a" already belongs to GET /a$`
}

// Conflicts registers two routes for the same requests.
func Conflicts(route *Router) {
	route.Get("/users/{user}", show)
	route.Get("/users/{id}", show) // want `^pattern "GET /users/\{id\}" conflicts with pattern "GET /users/\{user\}": GET /users/\{id\} matches the same requests as GET /users/\{user\}$`
}

// Fallbacks has one that never answers.
func Fallbacks(route *Router) {
	route.Fallback(show)
	route.Fallback(show) // want `^this fallback never answers, since the router has one for the same paths before it: keep one of the two$`
}

// Routes are those of an application.
func Routes() laravel.Routes {
	return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
		route.Get("/orders/{order}", func(r *Request) *web.Response { // want `^the handler always gets an empty "id", since its route GET /orders/{order} has only {order}$`
			return web.Text("order " + r.PathValue("id"))
		})
		// The handler does without the text.
		route.Get("/orders", func(r *web.Request) *web.Response {
			var res *Response = load(r.PathValue("id"))
			if res != nil {
				println("found")
			}

			return web.Text("ok")
		})
		// This one has a route with the parameter too.
		route.Get("/orders/{order}/items", Item)
		for _, handler := range []web.Handler{Item} {
			route.Get("/items/{id}", handler)
		}
	}}
}

func load(id string) *web.Response {
	if id == "" {
		return nil
	}

	return web.Text(id)
}

// Item shows an item.
func Item(r *web.Request) *Response { return web.Text("item " + r.PathValue("id")) }
