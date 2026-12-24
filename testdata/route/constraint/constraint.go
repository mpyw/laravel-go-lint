// Package constraint holds the cases of the constraints on a route's
// parameters. A report must not depend on what the analyzer can't see of the
// router that a function is given, so the oracle compiles the routes of a case
// on a router that adds nothing, on one whose prefix has the parameter {zone},
// and on one whose domain has {tenant}.
package constraint

import (
	"net/http"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/route/table"
)

func home(*web.Request) *web.Response { return web.NoContent() }

const braced = "{user}"

var (
	metrics http.Handler = http.NotFoundHandler()
	debug                = true
	users                = "/users"
	prefix               = "/area/{zone}"
	domain               = "{tenant}.test"
	broken               = "[a-z"
	number               = "id"
)

// A router is one that a case makes itself.
type router = func() *routing.Router

// Names are the cases of a name that no parameter can have.
var Names = []table.Case{
	func(route *routing.Router) {
		route.Get("/users/{user}", home).Where("{user}", routing.Number) // want `it restricts the parameter "{user}", but the route has no such parameter$`
	},
	func(route *routing.Router) {
		route.Prefix("/{team:slug}").Get("/users", home).Where("team:slug", routing.Alpha) // want `it restricts the parameter "team:slug", but the route has no such parameter$`
	},
	func(route *routing.Router) {
		route.Get("/users/{user}", home).Where(braced, routing.Number) // want `it restricts the parameter "{user}", but the route has no such parameter`
	},
	func(route *routing.Router) {
		route.Get("/posts/{post:slug}", home).Where("post:slug", routing.Alpha) // want `it restricts the parameter "post:slug", but the route has no such parameter(?<hint> \(write "post", without the :slug\))$`
	},
	func(route *routing.Router) {
		route.Get("/archive/{year?}", home).Where("year?", routing.Number) // want `it restricts the parameter "year\?", but the route has no such parameter(?<hint> \(write "year", without the \?\))$`
	},
	func(route *routing.Router) {
		route.Get("/files/{path...}", home).Where("path...", routing.Alpha) // want `it restricts the parameter "path\.\.\.", but the route has no such parameter(?<hint> \(write "path", without the \.\.\.\))$`
	},
	func(route *routing.Router) {
		route.Get("/users/{user_id}", home).Where("user-id", routing.Number) // want `it restricts the parameter "user-id", but the route has no such parameter$`
	},
	func(route *routing.Router) {
		route.Get("/users/{user}", home).Where("", routing.Number) // want `it restricts the parameter "", but the route has no such parameter`
	},
	func(route *routing.Router) {
		route.Domain("{account}.example.com").Get("/", home).Where("{account}", routing.Alpha) // want `it restricts the parameter "{account}", but the route has no such parameter`
	},

	// Each method that registers a route.
	func(route *routing.Router) {
		route.Handle("POST /hooks/{id}", metrics).Where("{id}", routing.Number)         // want `it restricts the parameter "{id}", but the route has no such parameter`
		route.Redirect("/old/{id}", "/new/{id}").Where("{id}", routing.Number)          // want `it restricts the parameter "{id}", but the route has no such parameter`
		route.Match([]string{"PUT"}, "/a/{id}", home).Where("{id}", routing.Number)     // want `it restricts the parameter "{id}", but the route has no such parameter`
		route.View("/about/{page}", "about", nil).Where("{page}", routing.AlphaNumeric) // want `it restricts the parameter "{page}", but the route has no such parameter`
	},

	// The report is at the name, wherever the call is in the chain.
	func(route *routing.Router) {
		(route.Get("/users/{user}", home).
			Where("user", routing.Number)).
			Where(
				"user ", // want `it restricts the parameter "user ", but the route has no such parameter`
				routing.Number,
			).
			Name("users.show")
	},

	// Where the route is registered, and what is done with it, doesn't matter.
	func(route *routing.Router) {
		if debug {
			route.Prefix("/{team}").Group(func(route *routing.Router) {
				added := route.Get("/users/{user}", home).Where("{user}", routing.Number) // want `it restricts the parameter "{user}", but the route has no such parameter`
				added.Name("users.show")
			})
		}
	},
	func(route *routing.Router) {
		route.Get(users+"/{user}", home).Where("{user}", routing.Number) // want `it restricts the parameter "{user}", but the route has no such parameter`
	},
}

// Later are the reports of a route that the framework rejects for another
// mistake first. The name is as wrong once that one is fixed.
var Later = []table.Case{
	func(route *routing.Router) {
		route.Get("/users/{user}", home).
			Where("{user}", routing.Number). // want `it restricts the parameter "{user}", but the route has no such parameter`
			Where("user?", routing.Number)   // want `it restricts the parameter "user\?", but the route has no such parameter`
	},
	func(route *routing.Router) {
		route.Get("/users/{user}", nil).Where("{user}", routing.Number) // want `it restricts the parameter "{user}", but the route has no such parameter`
	},
	func(route *routing.Router) {
		route.Redirect("/old/{id}", "/new/{user}").Where("{id}", routing.Number) // want `it restricts the parameter "{id}", but the route has no such parameter`
	},
	func(route *routing.Router) {
		route.Get("/archive/{year?}", nil).Where("year?", routing.Number) // want `it restricts the parameter "year\?", but the route has no such parameter$`
	},
	func(route *routing.Router) {
		route.Get("/users/{user-id}", home).Where("user-id", routing.Number) // want `"{user-id}" isn't a parameter: write {name}, {name\?}, {name\.\.\.}, or {name:field}, where name and field have letters, digits, and underscores$` `it restricts the parameter "user-id", but the route has no such parameter$`
	},
	// The name of a parameter that the route may lack comes first.
	func(route *routing.Router) {
		route.Get("/users/{user}", home).Where("zone", routing.Number).Where("{user}", routing.Number) // want `it restricts the parameter "{user}", but the route has no such parameter`
	},
}

// Whole are the cases of a router that the function makes, whose routes have
// no other parameters than those it shows.
var Whole = []router{
	func() *routing.Router {
		router := routing.New()
		router.Get("/users/{user}", home).Where("id", routing.Number) // want `it restricts the parameter "id", but the route has no such parameter`
		router.Get("/about", home).Where("page", routing.Alpha)       // want `it restricts the parameter "page", but the route has no such parameter`
		router.Get("/", home).Where("user", routing.Number)           // want `it restricts the parameter "user", but the route has no such parameter`

		return router
	},
	// The parameter's name is without its field.
	func() *routing.Router {
		router := routing.New()
		router.Get("/posts/{post:slug}", home).Where("slug", routing.Alpha) // want `it restricts the parameter "slug", but the route has no such parameter`
		router.Get("/blog/{post:slug}", home).Where("post", routing.Alpha)

		return router
	},
	// The prefix and the domain have parameters too.
	func() *routing.Router {
		router := routing.New()
		team := router.Domain("{account}.example.com").Prefix("/teams/{team}").Middleware()
		team.Get("/users/{user}", home).Where("account", routing.Alpha).Where("team", routing.Alpha).Where("user", routing.Number)
		team.Get("/roles", home).Where("team", routing.Alpha).Where("role", routing.Alpha) // want `it restricts the parameter "role", but the route has no such parameter`
		router.Get("/users", home).Where("account", routing.Alpha)                         // want `it restricts the parameter "account", but the route has no such parameter`

		return router
	},
	func() *routing.Router {
		router := routing.New()
		router.Prefix("/{team}").Group(func(route *routing.Router) {
			route.Get("/users", home).Where("team", routing.Alpha)
			route.Get("/roles", home).Where("role", routing.Alpha) // want `it restricts the parameter "role", but the route has no such parameter`
		})

		return router
	},
	func() *routing.Router {
		router := routing.New()
		router.Redirect("/old/{id}", "/new/{id}").Where("user", routing.Number) // want `it restricts the parameter "user", but the route has no such parameter`

		return router
	},
	// A route with a wrong constraint doesn't hold its name or its path.
	func() *routing.Router {
		router := routing.New()
		router.Get("/a", home).Name("a").Where("id", routing.Number) // want `it restricts the parameter "id", but the route has no such parameter`
		router.Get("/a", home).Name("a")
		router.Get("/b", home).Name("a") // want `the name "a" already belongs to GET /a`

		return router
	},

	// The framework rejects the route for its path or its redirect first, and
	// the parameters are known only once that is right.
	func() *routing.Router {
		router := routing.New()
		router.Get("/{team}/{team}", home).Where("user", routing.Number) // want `the parameter "team" appears twice`

		return router
	},
	func() *routing.Router {
		router := routing.New()
		router.Redirect("/old", "/new/{id}").Where("id", routing.Number)
		router.Get("/users", nil).Where("id", routing.Number)

		return router
	},

	// The constraints of a router and of a fallback aren't checked.
	func() *routing.Router {
		router := routing.New()
		router.Where("id", routing.Number).Get("/about", home)
		router.Fallback(home).Where("id", routing.Number)

		return router
	},

	// The analyzer doesn't know the whole router.
	func() *routing.Router {
		router := routing.New()
		if debug {
			router = router.Prefix("/{team}")
		}
		router.Get("/users", home).Where("team", routing.Alpha)

		return router
	},
	func() *routing.Router {
		router := routing.New()
		router.Prefix(prefix).Get("/users", home).Where("zone", routing.Alpha)
		router.Domain(domain).Get("/users", home).Where("tenant", routing.Alpha)

		return router
	},
	func() *routing.Router {
		router := scoped()
		router.Get("/users", home).Where("zone", routing.Alpha)

		return router
	},
}

func scoped() *routing.Router { return routing.New().Prefix("/area/{zone}") }

// Fine are the constraints that the framework takes on any router.
var Fine = []table.Case{
	func(route *routing.Router) {
		route.Get("/users/{user}", home).Where("user", routing.Number)
		route.Get("/posts/{post:slug}", home).Where("post", routing.Alpha)
		route.Get("/archive/{year?}/{month?}", home).Where("month", routing.Number).Where("year", routing.Number)
		route.Get("/files/{path...}", home).Where("path", routing.Alpha)
		route.Prefix("/teams/{team}").Get("/", home).Where("team", routing.Alpha)
		route.Domain("{account}.example.com").Get("/", home).Where("account", routing.Alpha)
	},
	// A router's constraint is for the routes that have the parameter.
	func(route *routing.Router) {
		route.Where("id", routing.Number).Get("/about", home)
		route.Where("{user}", routing.Number).Get("/users/{user}", home)
	},
	// A fallback's isn't checked.
	func(route *routing.Router) {
		route.Fallback(home).Where("{user}", routing.Number)
	},
}

// Depends are the constraints that the framework takes on one router and not
// on another, so the analyzer leaves them alone.
var Depends = []table.Case{
	func(route *routing.Router) {
		route.Get("/users/{user}", home).Where("zone", routing.Alpha)
	},
	func(route *routing.Router) {
		route.Prefix("/teams/{team}").Get("/users/{user}", home).Where("tenant", routing.Alpha)
	},
	// A domain leaves the prefix unknown.
	func(route *routing.Router) {
		route.Domain("admin.example.com").Get("/users/{user}", home).Where("zone", routing.Alpha)
	},
}
