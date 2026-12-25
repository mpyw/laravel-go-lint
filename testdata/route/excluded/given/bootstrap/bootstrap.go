// Package bootstrap builds options with a function that it is given.
package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"

	"example.com/app/route/excluded/given/routes"
)

// New builds the options of an application whose middleware change changes.
func New(change func(*laravel.Middleware, *config.Config)) laravel.Options {
	return laravel.Options{Routes: laravel.Routes{Web: routes.Web}, Middleware: change}
}
