// Package worker starts an application, and its API doesn't name the framework.
package worker

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"example.com/app/route/handled/aliased"
)

// serve takes any value, since a laravel.Routes here would name the framework.
func serve(any) {}

// Run gives the application its routes, one of which has the parameter that the handler reads.
func Run() {
	serve(laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders/{order}", aliased.Show) }})
}
