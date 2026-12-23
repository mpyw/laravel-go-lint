package constraint

import (
	"go.laravel.com/routing"
)

var (
	matches = routing.Matches
	fresh   = routing.New
)

// Unsure are constraints that stop the boot, and that the analyzer leaves
// alone. The oracle doesn't run them.
var Unsure = []router{
	// A name or a pattern that isn't a constant, and one in a function's
	// variable.
	func() *routing.Router {
		router := routing.New()
		router.Get("/users/{user}", home).Where(number, routing.Number)
		router.Get("/posts/{slug}", home).Where("slug", routing.Matches(broken))
		router.Get("/pages/{slug}", home).Where("slug", matches("[a-z"))

		return router
	},

	// A route in a variable, which may be a fallback.
	func() *routing.Router {
		router := routing.New()
		added := router.Get("/users/{user}", home)
		added.Where("{user}", routing.Number)

		return router
	},
	func() *routing.Router {
		router := routing.New()
		(*routing.Route).Where(router.Get("/users/{user}", home), "{user}", routing.Number)

		return router
	},

	// A route that the walk over the function doesn't follow.
	func() *routing.Router {
		router := routing.New()
		if debug {
			router.Get("/users/{user}", home).Where("id", routing.Number)
		}

		return router
	},
	func() *routing.Router {
		router := routing.New()
		added := router.Get("/users/{user}", home).Where("id", routing.Number)
		added.Name("users.show")

		return router
	},

	// A router that comes from elsewhere.
	func() *routing.Router {
		router := fresh()
		router.Get("/users/{user}", home).Where("id", routing.Number)

		return router
	},
}
