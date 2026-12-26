// Package faked gives a handler a route that has the parameter that it reads, and only a
// test of package mounts imports it. So it hides no report there.
package faked

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"example.com/app/route/handled/blog"
)

// Options is an application of the test.
var Options = laravel.Options{Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
	route.Get("/banners/{id}", blog.Banner)
}}}
