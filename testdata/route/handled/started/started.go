// Package started has one more route of the handler, without the parameter. Package worker has
// one with it, which only package starter's fact tells, so there is no report.
package started

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"example.com/app/route/handled/aliased"
	"example.com/app/route/handled/starter"
)

// Routes are those of an application.
func Routes() laravel.Routes {
	starter.Start()

	return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/orders/{id}", aliased.Show) }}
}
