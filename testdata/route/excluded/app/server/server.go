// Package server builds the application's options of those of package
// excluding, which reports its routes.
package server

import (
	laravel "go.laravel.com"

	"example.com/app/route/excluded/app/excluding"
)

// Options adds nothing that a route sees.
func Options() laravel.Options {
	base := excluding.Options()

	return laravel.Options{Routes: base.Routes}
}
