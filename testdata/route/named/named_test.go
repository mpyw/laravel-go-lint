package named

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/urls"
)

// The applications that a test builds have routes of their own. They say
// nothing of a call outside the tests: one of package named to posts.show
// still needs its parameter, and one to mounted.show isn't reported.
var (
	_ = laravel.Routes{Bare: Mounted}
	_ = laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
		route.Get("/stubs/{stub}", show).Name("stubs.show")
		route.Get("/newest", show).Name("posts.show")
	}}
)

// Stubs are the cases of a call in a test.
var Stubs = []Case{
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "stubs.show") // want `route "stubs\.show": missing the "stub" parameter`
	},
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "mounted.show") // want `route "mounted\.show": missing the "mount" parameter`
	},
	// One of the two applications has a route that needs nothing.
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "posts.show") },
}
