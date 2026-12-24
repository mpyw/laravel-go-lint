// Package routes registers routes as a new application does: in functions that
// package bootstrap gives to Laravel.
package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Web registers the routes of the pages. This package doesn't show that the
// router has no prefix of names, so the handler's call isn't reported here.
func Web(route *routing.Router, _ *config.Config) {
	route.Get("/orders/{order}", func(*web.Request) *web.Response {
		return web.RedirectRoute("orders.show")
	}).Name("orders.show")
}

// API registers the routes of the API.
func API(route *routing.Router, _ *config.Config) {
	route.Get("/orders/{order}/items/{item}", func(*web.Request) *web.Response {
		return web.NoContent()
	}).Name("api.items.show")
}
