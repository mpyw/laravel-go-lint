// Package path holds the cases of the paths of routes that the routetable
// analyzer checks. A case registers one route on a router. The oracle
// compiles the router with Handler, as laravel.New does, and holds the error
// it gives the route to the case's want. It does so again under a prefix,
// which the analyzer can't see, since the report must not depend on one.
package path

import (
	"net/http"

	"go.laravel.com/head"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func home(*web.Request) *web.Response { return web.NoContent() }

var (
	metrics http.Handler = http.NotFoundHandler()
	debug                = true
)

const users = "/users"

// admin adds the routes of the admin pages, given any router.
func admin(route *routing.Router) *routing.Route {
	return route.Get("/user-{id}", home) // want `"user-{id}" mixes text and a parameter: a parameter fills a whole segment, as in /users/{user}`
}

// Paths are the cases of a route's own path.
var Paths = []func(route *routing.Router) *routing.Route{
	func(route *routing.Router) *routing.Route { return route.Get("/", home) },
	func(route *routing.Router) *routing.Route { return route.Get("", home) },
	func(route *routing.Router) *routing.Route { return route.Get("/users/{user}", home) },
	func(route *routing.Router) *routing.Route { return route.Get("posts/{post:slug}/comments/{_c2}", home) },
	func(route *routing.Router) *routing.Route { return route.Get("/{year?}", home) },
	func(route *routing.Router) *routing.Route { return route.Get("/archive/{year?}/{month?}", home) },
	func(route *routing.Router) *routing.Route { return route.Get("/files/{path...}", home) },
	func(route *routing.Router) *routing.Route { return route.Get("/files/a-b_c.d/%7Bx%7D", home) },
	// The slashes at both ends of a path go, however many.
	func(route *routing.Router) *routing.Route { return route.Get("//users//", home) },

	// An empty segment.
	func(route *routing.Router) *routing.Route { return route.Get("/a//b", home) }, // want `a path can't have an empty segment`

	// Text beside a parameter.
	func(route *routing.Router) *routing.Route { return route.Get("/users/user-{id}", home) },  // want `"user-{id}" mixes text and a parameter: a parameter fills a whole segment, as in /users/{user}`
	func(route *routing.Router) *routing.Route { return route.Get("/files/{name}.pdf", home) }, // want `"{name}\.pdf" mixes text and a parameter: a parameter fills a whole segment, as in /users/{user}`
	func(route *routing.Router) *routing.Route { return route.Get("/users/{user", home) },      // want `"{user" mixes text and a parameter: a parameter fills a whole segment, as in /users/{user}`
	func(route *routing.Router) *routing.Route { return route.Get("/users/user}", home) },      // want `"user}" mixes text and a parameter: a parameter fills a whole segment, as in /users/{user}`
	func(route *routing.Router) *routing.Route { return route.Get(users+"/\"{id}", home) },     // want `"\\"{id}" mixes text and a parameter: a parameter fills a whole segment, as in /users/{user}`

	// Braces around something that isn't a parameter.
	func(route *routing.Router) *routing.Route { return route.Get("/users/{user-id}", home) },   // want `"{user-id}" isn't a parameter: write {name}, {name\?}, {name\.\.\.}, or {name:field}, where name and field have letters, digits, and underscores`
	func(route *routing.Router) *routing.Route { return route.Get("/users/{}", home) },          // want `"{}" isn't a parameter: write {name}, {name\?}, {name\.\.\.}, or {name:field}, where name and field have letters, digits, and underscores`
	func(route *routing.Router) *routing.Route { return route.Get("/users/{1st}", home) },       // want `"{1st}" isn't a parameter: write {name}, {name\?}, {name\.\.\.}, or {name:field}, where name and field have letters, digits, and underscores`
	func(route *routing.Router) *routing.Route { return route.Get("/{$}", home) },               // want `"{\$}" isn't a parameter: write {name}, {name\?}, {name\.\.\.}, or {name:field}, where name and field have letters, digits, and underscores`
	func(route *routing.Router) *routing.Route { return route.Get("/files/{p:name...}", home) }, // want `"{p:name\.\.\.}" isn't a parameter: write {name}, {name\?}, {name\.\.\.}, or {name:field}, where name and field have letters, digits, and underscores`
	func(route *routing.Router) *routing.Route { return route.Get("/posts/{post:}", home) },     // want `"{post:}" isn't a parameter: write {name}, {name\?}, {name\.\.\.}, or {name:field}, where name and field have letters, digits, and underscores`
	func(route *routing.Router) *routing.Route { return route.Get("/{a}-{b}", home) },           // want `"{a}-{b}" isn't a parameter: write {name}, {name\?}, {name\.\.\.}, or {name:field}, where name and field have letters, digits, and underscores`

	// Something after an optional parameter.
	func(route *routing.Router) *routing.Route { return route.Get("/posts/{post?}/comments", home) }, // want `only the last parameters of a path may be optional, and "comments" follows one`
	func(route *routing.Router) *routing.Route { return route.Get("/{a?}/{b?}/{c}", home) },          // want `only the last parameters of a path may be optional, and "{c}" follows one`
	func(route *routing.Router) *routing.Route { return route.Get("/{a?}/{b...}", home) },            // want `only the last parameters of a path may be optional, and "{b\.\.\.}" follows one`

	// Something after the rest of the path.
	func(route *routing.Router) *routing.Route { return route.Get("/{path...}/edit", home) }, // want `"{path\.\.\.}" matches the rest of the path, so it must come last`
	func(route *routing.Router) *routing.Route { return route.Get("/{path...}/{x?}", home) }, // want `"{path\.\.\.}" matches the rest of the path, so it must come last`

	// A parameter twice.
	func(route *routing.Router) *routing.Route { return route.Get("/teams/{team}/users/{team}", home) }, // want `the parameter "team" appears twice`
	func(route *routing.Router) *routing.Route { return route.Get("/posts/{post:slug}/{post?}", home) }, // want `the parameter "post" appears twice`
	func(route *routing.Router) *routing.Route { return route.Get("/files/{path}/{path...}", home) },    // want `the parameter "path" appears twice`

	// A space or a tab.
	func(route *routing.Router) *routing.Route { return route.Get("/about us", home) },      // want `a route's path can't contain spaces`
	func(route *routing.Router) *routing.Route { return route.Get("/about\tus", home) },     // want `a route's path can't contain spaces`
	func(route *routing.Router) *routing.Route { return route.Get("GET /users", home) },     // want `a route's path can't contain spaces`
	func(route *routing.Router) *routing.Route { return route.Get("/users/{user} ", home) }, // want `a route's path can't contain spaces`

	// The framework gives only the first of several problems. A space comes
	// before the others, which come in the order of the segments.
	func(route *routing.Router) *routing.Route { return route.Get("/a//user-{id}/b c", home) },     // want `a route's path can't contain spaces`
	func(route *routing.Router) *routing.Route { return route.Get("/user-{id}//{user-id}", home) }, // want `"user-{id}" mixes text and a parameter: a parameter fills a whole segment, as in /users/{user}`
	func(route *routing.Router) *routing.Route { return route.Get("/{a}/{b?}/{a}", home) },         // want `only the last parameters of a path may be optional, and "{a}" follows one`
	func(route *routing.Router) *routing.Route { return route.Get("/{a}/{a...}/b", home) },         // want `"{a\.\.\.}" matches the rest of the path, so it must come last`
	func(route *routing.Router) *routing.Route { return route.Get("/{a}/{a}/user-{id}", home) },    // want `the parameter "a" appears twice`
}

// Methods are the cases of each method that registers a route.
var Methods = []func(route *routing.Router) *routing.Route{
	func(route *routing.Router) *routing.Route { return route.Post("/a//b", home) },                   // want `a path can't have an empty segment`
	func(route *routing.Router) *routing.Route { return route.Put("/a//b", home) },                    // want `a path can't have an empty segment`
	func(route *routing.Router) *routing.Route { return route.Patch("/a//b", home) },                  // want `a path can't have an empty segment`
	func(route *routing.Router) *routing.Route { return route.Delete("/a//b", home) },                 // want `a path can't have an empty segment`
	func(route *routing.Router) *routing.Route { return route.Options("/a//b", home) },                // want `a path can't have an empty segment`
	func(route *routing.Router) *routing.Route { return route.Any("/a//b", home) },                    // want `a path can't have an empty segment`
	func(route *routing.Router) *routing.Route { return route.Match([]string{"get"}, "/a//b", home) }, // want `a path can't have an empty segment`
	func(route *routing.Router) *routing.Route { return route.View("/a//b", "about", nil) },           // want `a path can't have an empty segment`
	func(route *routing.Router) *routing.Route { return route.Inertia("/a//b", "About") },             // want `a path can't have an empty segment`
	func(route *routing.Router) *routing.Route { return route.Redirect("/a//b", "/{c}") },             // want `a path can't have an empty segment`
	func(route *routing.Router) *routing.Route { return route.PermanentRedirect("/a//b", "/c") },      // want `a path can't have an empty segment`
	func(route *routing.Router) *routing.Route { return route.Match(nil, "/a/b", home) },
	func(route *routing.Router) *routing.Route { return route.View("/a", "a//b {c}-", nil) },
	func(route *routing.Router) *routing.Route { return route.Inertia("/a", "a//b") },
	func(route *routing.Router) *routing.Route { return route.Redirect("/a", "https://example.com//b c") },

	// Handle takes a method before the path, up to the first space.
	func(route *routing.Router) *routing.Route { return route.Handle("/metrics", metrics) },
	func(route *routing.Router) *routing.Route { return route.Handle("GET /metrics", metrics) },
	func(route *routing.Router) *routing.Route { return route.Handle("GET \t /metrics ", metrics) },
	func(route *routing.Router) *routing.Route { return route.Handle("GET /metrics/user-{id}", metrics) }, // want `"user-{id}" mixes text and a parameter: a parameter fills a whole segment, as in /users/{user}`
	func(route *routing.Router) *routing.Route { return route.Handle("/a//b", metrics) },                  // want `a path can't have an empty segment`
	func(route *routing.Router) *routing.Route { return route.Handle("GET /a b", metrics) },               // want `a route's path can't contain spaces`
	func(route *routing.Router) *routing.Route { return route.Handle("GET\t/a", metrics) },                // want `a route's path can't contain spaces`
	func(route *routing.Router) *routing.Route { return route.Handle("/a//b", nil) },                      // want `a path can't have an empty segment`
}

// Prefixes are the cases of the prefixes in the registration's expression.
var Prefixes = []func(route *routing.Router) *routing.Route{
	func(route *routing.Router) *routing.Route { return route.Prefix("/admin/").Get("/users", home) },
	func(route *routing.Router) *routing.Route { return route.Prefix("").Get("/", home) },
	func(route *routing.Router) *routing.Route { return route.Prefix("/teams/{team}").Get("/{user}", home) },
	func(route *routing.Router) *routing.Route { return route.Prefix("/teams/{team}").Get("/{team}", home) }, // want `the parameter "team" appears twice`
	func(route *routing.Router) *routing.Route { return (route.Prefix)("/{a?}").Get("/b", home) },            // want `only the last parameters of a path may be optional, and "b" follows one`
	func(route *routing.Router) *routing.Route {
		return route.Prefix("/{a?}").Prefix("/b").Get("/", home) // want `only the last parameters of a path may be optional, and "b" follows one`
	},
	func(route *routing.Router) *routing.Route { return route.Prefix("/{a...}").Get("/", home) },
	func(route *routing.Router) *routing.Route { return route.Prefix("/{a...}").Get("/b", home) }, // want `"{a\.\.\.}" matches the rest of the path, so it must come last`
	func(route *routing.Router) *routing.Route {
		return (route.Prefix("/{a}").Prefix("/{a}")).Get("/", home) // want `the parameter "a" appears twice`
	},
	func(route *routing.Router) *routing.Route { return route.Prefix("/user-{id}").Get("/b c", home) }, // want `a route's path can't contain spaces`

	// The other methods that give a router keep its prefix.
	func(route *routing.Router) *routing.Route {
		return route.Prefix("/{a}").Name("a.").Domain("example.com").Middleware().Without().JSON().
			Precognitive().Where("a", routing.Number).Limits(web.Limits{}).Timeout(0).WithHead(head.Head{}).
			Get("/{a}", home) // want `the parameter "a" appears twice`
	},

	// The report is at the argument that holds the problem.
	func(route *routing.Router) *routing.Route {
		return route.
			Prefix("/admin").
			Prefix("/user-{id}"). // want `"user-{id}" mixes text and a parameter: a parameter fills a whole segment, as in /users/{user}`
			Get("/a//b", home)
	},
	func(route *routing.Router) *routing.Route {
		return route.
			Prefix("/user-{id}").
			Get("/b c", home). // want `a route's path can't contain spaces`
			Name("b")
	},

	// A fallback answers its router's prefix.
	func(route *routing.Router) *routing.Route { return route.Fallback(home) },
	func(route *routing.Router) *routing.Route { return route.Prefix("/admin").Fallback(home) },
	func(route *routing.Router) *routing.Route { return route.Prefix("/teams/{team}/{team}").Fallback(home) }, // want `the parameter "team" appears twice`

	// A prefix that isn't a constant ends the reading. What comes after it
	// has its problem whatever the prefix is.
	func(route *routing.Router) *routing.Route {
		prefix := "/admin"
		return route.Prefix("/{a}").Prefix(prefix).Prefix("/b").Get("/c//d", home) // want `a path can't have an empty segment`
	},
}

// Places are the cases of where a registration is written. The path is wrong
// wherever it is.
var Places = []func(route *routing.Router) *routing.Route{
	admin,
	func(route *routing.Router) *routing.Route {
		if debug {
			return route.Get("/user-{id}", home) // want `"user-{id}" mixes text and a parameter: a parameter fills a whole segment, as in /users/{user}`
		}
		return nil
	},
	func(route *routing.Router) *routing.Route {
		api := route.Prefix("/api").JSON()
		return api.Get("/user-{id}", home) // want `"user-{id}" mixes text and a parameter: a parameter fills a whole segment, as in /users/{user}`
	},
	func(route *routing.Router) (added *routing.Route) {
		route.Prefix("/admin").Group(func(route *routing.Router) {
			added = route.Get("/users", home)
		})
		return added
	},
	func(route *routing.Router) *routing.Route {
		app := struct{ *routing.Router }{route}
		return app.Get("/user-{id}", home) // want `"user-{id}" mixes text and a parameter: a parameter fills a whole segment, as in /users/{user}`
	},
}

// Others are the cases that the framework rejects in words that the analyzer
// doesn't report.
var Others = []func(route *routing.Router) *routing.Route{
	// A route without a handler is rejected before its path is read.
	func(route *routing.Router) *routing.Route { return route.Get("/user-{id}", nil) },
	func(route *routing.Router) *routing.Route { return route.Match(nil, "/user-{id}", (nil)) },
	func(route *routing.Router) *routing.Route { return route.Prefix("/user-{id}").Fallback(nil) },
	// The text before the first space is the method.
	func(route *routing.Router) *routing.Route { return route.Handle("/user-{id} /b", metrics) },
	// http.ServeMux takes no path with a dot segment.
	func(route *routing.Router) *routing.Route { return route.Get("/a/../b", home) },
	func(route *routing.Router) *routing.Route { return route.Redirect("/a", "/{b}") },
}
