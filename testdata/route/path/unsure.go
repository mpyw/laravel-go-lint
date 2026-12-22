package path

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

var (
	wrong = "/user-{id}"
	get   = (*routing.Router).Get
)

// A getter is any type with a Get of the router's shape.
type getter interface {
	Get(uri string, handler web.Handler) *routing.Route
}

// Own has methods with the names of a router's, which take any text.
type Own struct{}

// Get isn't a router's.
func (Own) Get(string, web.Handler) *routing.Route { return nil }

// Prefix isn't a router's.
func (Own) Prefix(string) *routing.Router { return routing.New() }

func dynamic() ([]string, string, web.Handler) { return nil, wrong, home }

// Unsure are routes that the analyzer leaves alone. The framework rejects
// most of them. The oracle doesn't run them.
var Unsure = []func(route *routing.Router){
	func(route *routing.Router) { route.Get(wrong, home) },
	func(route *routing.Router) { route.Match(dynamic()) },
	func(route *routing.Router) { route.Prefix(wrong).Get("/", home) },
	func(route *routing.Router) { route.Prefix("/user-{id}").Get(wrong, home) },
	// The words name the segment after the optional one, which is wrong's.
	func(route *routing.Router) { route.Prefix("/{a?}").Prefix(wrong).Get("/b", home) },
	func(route *routing.Router) { get(route, "/user-{id}", home) },
	func(route *routing.Router) { (*routing.Router).Get(route, "/user-{id}", home) },
	func(route *routing.Router) { (*routing.Router).Prefix(route, "/user-{id}").Get("/", home) },
	func(route *routing.Router) {
		field := struct {
			Get func(*routing.Router, string, web.Handler) *routing.Route
		}{get}
		field.Get(route, "/user-{id}", home)
	},
	func(route *routing.Router) { getter(route).Get("/user-{id}", home) },
	func(route *routing.Router) { Own{}.Get("/user-{id}", home) },
	func(route *routing.Router) { Own{}.Prefix("/user-{id}").Get("/", home) },

	// The prefix is in another expression.
	func(route *routing.Router) {
		team := route.Prefix("/{team}")
		team.Get("/{team}", home)
	},
	func(route *routing.Router) {
		route.Prefix("/user-{id}").Group(func(route *routing.Router) { route.Get("/", home) })
	},
	// A prefix alone registers no route.
	func(route *routing.Router) { _ = route.Prefix("/user-{id}") },

	// These register several routes.
	func(route *routing.Router) { route.Resource("user-{id}", routing.Resource{Index: home}) },
	func(route *routing.Router) { route.Singleton("user-{id}", routing.Singleton{Show: home}) },
}
