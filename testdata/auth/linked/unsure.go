package linked

import (
	"go.laravel.com"

	"example.com/app/auth/linked/routes"
)

// Unreadable gives an APIPrefix that the router can't read, which the analyzer is silent
// on: the application fails for the path.
func Unreadable() laravel.Options {
	return laravel.Options{Routes: laravel.Routes{APIPrefix: "/{", API: routes.Stateless}}
}
