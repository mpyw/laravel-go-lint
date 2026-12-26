// Package reassigned sets the prefix of its API routes after it makes them. The analyzer is
// silent on those.
package reassigned

import (
	"go.laravel.com"

	"example.com/app/auth/linked/routes"
)

// Options sets a prefix with the token.
func Options() laravel.Options {
	options := laravel.Options{Routes: laravel.Routes{API: routes.Stateless}}
	options.Routes.APIPrefix = "/t/{token}"

	return options
}
