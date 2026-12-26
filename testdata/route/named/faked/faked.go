// Package faked has a route with the name of one of the program, which needs no parameter.
// Only a test of package bootstrap imports it, so it hides no report there, but a call in
// that test may be to it.
package faked

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Options is an application of the test.
var Options = laravel.Options{Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
	route.Get("/orders", func(*web.Request) *web.Response { return web.Text("") }).Name("orders.show")
}}}
