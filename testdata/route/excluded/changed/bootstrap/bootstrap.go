// Package bootstrap builds options that say nothing of the middleware.
package bootstrap

import (
	laravel "go.laravel.com"

	"example.com/app/route/excluded/changed/routes"
)

// Options builds the application's options, which the program changes.
func Options() laravel.Options {
	return laravel.Options{Routes: laravel.Routes{Web: routes.Web}}
}
