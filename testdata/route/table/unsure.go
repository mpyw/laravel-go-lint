package table

import "go.laravel.com/routing"

func admin(route *routing.Router) { route.Get("/a", home).Name("a") }

// Unsure are routes that the analyzer leaves alone, though the framework
// rejects one of each case. The oracle doesn't run them.
var Unsure = []Case{
	// A route that may not be registered.
	func(route *routing.Router) {
		if debug {
			route.Get("/a", home).Name("a")
		}
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		route.Get("/a", home).Name("a")
		for range 1 {
			route.Get("/b", home).Name("a")
		}
	},
	func(route *routing.Router) {
		if !debug {
			return
		}
		route.Get("/a", home).Name("a")
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		register := func() {
			route.Get("/a", home).Name("a")
			route.Get("/b", home).Name("a")
		}
		register()
	},

	// A route of another function.
	func(route *routing.Router) {
		admin(route)
		route.Group(admin)
		route.Get("/b", home).Name("a")
	},

	// A router that the analyzer doesn't know to have the table.
	func(route *routing.Router) {
		site := struct{ router *routing.Router }{route}
		site.router.Get("/a", home).Name("a")
		site.router.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		same := func(route *routing.Router) *routing.Router { return route }
		same(route).Get("/a", home).Name("a")
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		route.Domain("").Get("/a", home).Name("a")
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		route.Domain(domain).Get("/a", home).Name("a")
		route.Prefix(prefix).Get("/b", home).Name("a")
		route.Get("/c", home).Name("a")
	},
	func(route *routing.Router) {
		var other = route
		other.Get("/a", home).Name("a")
		route.Get("/b", home).Name("a")
	},

	// A route that is used, whose name may change later.
	func(route *routing.Router) {
		added := route.Get("/a", home)
		added.Name("a")
		route.Get("/b", home).Name("a")
	},

	// A part that isn't a constant.
	func(route *routing.Router) {
		path := "/a"
		route.Get(path, home).Name("a")
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		label := "a"
		route.Get("/a", home).Name(label)
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		label := "a"
		admin := route.Name("admin.")
		admin.Get("/a", home).Name(label)
		admin.Get("/b", home).Name(label)
	},
	func(route *routing.Router) {
		parameter := "id"
		route.Get("/a/{id}", home).Name("a").Where(parameter, routing.Number)
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		to := "/"
		route.Redirect("/a", to).Name("a")
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		methods, method := []string{"GET"}, "GET"
		route.Match(methods, "/a", home).Name("a")
		route.Match([]string{method}, "/b", home).Name("a")
		route.Get("/c", home).Name("a")
	},

	// These register several routes.
	func(route *routing.Router) {
		route.Resource("photos", routing.Resource{Index: home})
		route.Get("/a", home).Name("photos.index")
	},
}
