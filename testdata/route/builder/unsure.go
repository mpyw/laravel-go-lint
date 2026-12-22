package builder

import (
	"context"

	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// A prefixer is any type with a Prefix of the router's shape.
type prefixer interface {
	Prefix(prefix string) *routing.Router
}

// Own has a router's methods, and a Prefix of its own, which may do anything.
type Own struct{ *routing.Router }

// Prefix isn't the router's.
func (o Own) Prefix(prefix string) *routing.Router {
	o.Static(prefix)

	return o.Router
}

var kept *routing.Router

func use(*routing.Router) error { return nil }

func two(route *routing.Router) (*routing.Router, error) { return route, nil }

func give(route *routing.Router) *routing.Router { return route.Prefix("/admin") }

// Unsure are statements that the analyzer leaves alone, with the framework's
// functions and with others. The oracle doesn't run them.
var Unsure = []func(route *routing.Router){
	// The result goes somewhere.
	func(route *routing.Router) { route.Prefix("/admin").Get("/", nil) },
	func(route *routing.Router) { route.Prefix("/admin").Group(func(*routing.Router) {}) },
	func(route *routing.Router) { kept = route.Prefix("/admin") },
	func(route *routing.Router) { route = route.Prefix("/admin") },
	func(route *routing.Router) { use(route.Prefix("/admin")) },
	func(route *routing.Router) { _ = use(route.Prefix("/admin")) },
	func(route *routing.Router) { _ = []*routing.Router{route.Prefix("/admin")} },
	func(route *routing.Router) { defer route.Prefix("/admin").Get("/", nil) },
	func(route *routing.Router) {
		routers := make(chan *routing.Router, 1)
		routers <- route.Prefix("/admin")
		<-routers
	},
	// Nothing uses it, but another statement holds it.
	func(route *routing.Router) {
		admin := route.Prefix("/admin")
		_ = admin
	},
	func(route *routing.Router) { var _ = route.Prefix("/admin") },

	// The call may be of something else.
	func(route *routing.Router) { prefixer(route).Prefix("/admin") },
	func(route *routing.Router) { Own{route}.Prefix("/admin") },
	func(route *routing.Router) {
		prefix := route.Prefix
		prefix("/admin")
	},
	func(route *routing.Router) { _, _ = two(route) },
	func(route *routing.Router) { give(route) },

	// It panics for a nil context.
	func(route *routing.Router) {
		var ctx context.Context
		(&web.Request{}).WithContext(ctx)
	},
	// These change no copy: they make a value.
	func(route *routing.Router) { routing.New() },
	func(route *routing.Router) { middleware.ThrottlePerMinute(1) },
}
