// Package table holds the cases of the routes that the routetable analyzer
// knows to be on one router, and of their names. A case registers routes on a
// router. The oracle compiles the router with Handler, as laravel.New does,
// and holds the errors of its routes to the case's wants. It does so again on
// a router with a prefix, a domain, and a prefix of names, which the analyzer
// can't see: a report must not depend on them.
package table

import (
	"net/http"

	"go.laravel.com/head"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// A Case registers routes on a router.
type Case = func(route *routing.Router)

func home(*web.Request) *web.Response { return web.NoContent() }

var (
	metrics http.Handler = http.NotFoundHandler()
	debug                = true

	// The oracle takes these out of the framework's words, as it does with
	// what the analyzer can't see of the router that a case is given.
	domain = "tenant.test"
	prefix = "/area/zone"
	names  = "area."

	shared *routing.Router
)

func rename() { shared = shared.Name("admin.") }

func set(router **routing.Router, to *routing.Router) { *router = to }

func run(f func()) int {
	f()

	return 0
}

// ran is a middleware that runs f when it is made.
func ran(f func()) web.Middleware {
	f()

	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response { return next(r) })
}

func two(route *routing.Router) (*routing.Router, int) { return route, 0 }

const name = "users.show"

// Names are the cases of a route's name.
var Names = []Case{
	func(route *routing.Router) {
		route.Get("/users/{user}", home).Name(name)
		route.Get("/account", home).Name("users.show") // want `the name "users\.show" already belongs to GET /users/{user}$`
	},
	func(route *routing.Router) {
		route.Get("/users", home).Name("users.index")
		route.Get("/users/{user}", home).Name("users.show")
		route.Get("/about", home)
		route.Get("/contact", home)
	},
	// Each later route is wrong, and the name stays the first one's.
	func(route *routing.Router) {
		route.Get("/a", home).Name("a")
		route.Get("/b", home).Name("a") // want `the name "a" already belongs to GET /a`
		route.Get("/c", home).Name("a") // want `the name "a" already belongs to GET /a`
	},
	// The report is at the name.
	func(route *routing.Router) {
		route.Get("/a", home).Name("a")
		route.Get("/b", home).
			Middleware().
			Name("a") // want `the name "a" already belongs to GET /a`
	},
	// The last of a route's names counts, and its other settings keep it.
	func(route *routing.Router) {
		route.Get("/a/{id}", home).Name("b").Name("a").Middleware().Precognitive().Without().WithHead(head.Head{}).Where("id", routing.Number).Limits(web.Limits{}).Timeout(0)
		(route.Get("/b", home).Name("b")).Middleware()
		route.Get("/c", home).Name("a") // want `the name "a" already belongs to GET /a/{id}`
	},
	// Where may name a parameter of the domain.
	func(route *routing.Router) {
		route.Domain("{account}.example.com").Get("/a", home).Name("a").Where("account", routing.Alpha)
		route.Get("/b", home).Name("a") // want `the name "a" already belongs to GET {account}\.example\.com/a`
	},
	// An empty name is none.
	func(route *routing.Router) {
		route.Get("/a", home).Name("")
		route.Get("/b", home).Name("")
	},
	// A router's prefix is a part of the name.
	func(route *routing.Router) {
		route.Name("admin.").Get("/admin/users", home).Name("users")
		route.Get("/users", home).Name("users")
		route.Name("admin.").Name("users.").Get("/admin/users/{user}", home).Name("show")
		route.Get("/a", home).Name("admin.users")                   // want `the name "admin\.users" already belongs to GET /admin/users`
		route.Name("admin.users.").Get("/b", home).Name("show")     // want `the name "admin\.users\.show" already belongs to GET /admin/users/{user}(?<hint> \(the router starts each name with "admin\.users\."\))$`
		route.Name("admin.").Name("users").Get("/c", home).Name("") // want `the name "admin\.users" already belongs to GET /admin/users(?<hint> \(the router starts each name with "admin\.users"\))$`
	},
	// The routes of every domain share the names.
	func(route *routing.Router) {
		route.Domain("{account}.example.com").Get("/", home).Name("home")
		route.Domain("admin.example.com").Get("/", home).Name("home") // want `the name "home" already belongs to GET {account}\.example\.com/`
	},
}

// Methods are the cases of what each method registers. The words hold it.
var Methods = []Case{
	func(route *routing.Router) {
		route.Get("/a", home).Name("get")
		route.Post("/a", home).Name("post")
		route.Put("/a", home).Name("put")
		route.Patch("/a", home).Name("patch")
		route.Delete("/a", home).Name("delete")
		route.Options("/a", home).Name("options")
		route.Any("/b", home).Name("any")
		route.Match([]string{"get", http.MethodPost}, "/c", home).Name("match")
		route.Match(nil, "/d", home).Name("nil")
		route.Match([]string{}, "/e", home).Name("empty")
		route.Handle("/f", metrics).Name("handle")
		route.Handle("post  /g", metrics).Name("handle-post")
		route.Redirect("/h/{id}", "/users/{id}").Name("redirect")
		route.PermanentRedirect("/i", "/").Name("permanent")
		route.View("/j", "about", nil).Name("view")
		route.Inertia("/k", "About").Name("inertia")

		route.Get("/z/1", home).Name("get")          // want `the name "get" already belongs to GET /a`
		route.Get("/z/2", home).Name("post")         // want `the name "post" already belongs to POST /a`
		route.Get("/z/3", home).Name("put")          // want `the name "put" already belongs to PUT /a`
		route.Get("/z/4", home).Name("patch")        // want `the name "patch" already belongs to PATCH /a`
		route.Get("/z/5", home).Name("delete")       // want `the name "delete" already belongs to DELETE /a`
		route.Get("/z/6", home).Name("options")      // want `the name "options" already belongs to OPTIONS /a`
		route.Get("/z/7", home).Name("any")          // want `the name "any" already belongs to ANY /b`
		route.Get("/z/8", home).Name("match")        // want `the name "match" already belongs to GET\|POST /c`
		route.Get("/z/9", home).Name("nil")          // want `the name "nil" already belongs to ANY /d`
		route.Get("/z/10", home).Name("empty")       // want `the name "empty" already belongs to ANY /e`
		route.Get("/z/11", home).Name("handle")      // want `the name "handle" already belongs to ANY /f`
		route.Get("/z/12", home).Name("handle-post") // want `the name "handle-post" already belongs to POST /g`
		route.Get("/z/13", home).Name("redirect")    // want `the name "redirect" already belongs to ANY /h/{id}`
		route.Get("/z/14", home).Name("permanent")   // want `the name "permanent" already belongs to ANY /i`
		route.Get("/z/15", home).Name("view")        // want `the name "view" already belongs to GET /j`
		route.Get("/z/16", home).Name("inertia")     // want `the name "inertia" already belongs to GET /k`
	},
	// The names of fallbacks aren't looked up, so two may have one.
	func(route *routing.Router) {
		route.Fallback(home).Name("missing")
		route.Get("/missing", home).Name("missing")
		route.Prefix("/api").Fallback(home).Name("missing")
	},
}

// Routers are the cases of the routers that share a table.
var Routers = []Case{
	// A router in a variable, and one of it.
	func(route *routing.Router) {
		admin := route.Prefix("/admin").Name("admin.").Middleware().JSON()
		users := (admin).Prefix("/users")
		users.Get("/", home).Name("users")
		admin.Get("/people", home).Name("users") // want `the name "admin\.users" already belongs to GET /admin/users(?<hint> \(the router starts each name with "admin\."\))$`
		route.Get("/users", home).Name("users")
	},
	func(route *routing.Router) {
		route.Get("/a", home).Name("a")
		route = route.Name("admin.")
		route.Get("/b", home).Name("a")
		{
			route = route.Prefix("/admin")
			route.Get("/c", home).Name("a") // want `the name "admin\.a" already belongs to GET /b(?<hint> \(the router starts each name with "admin\."\))$`
		}
	},
	func(route *routing.Router) {
		admin, api := route.Name("admin."), route.Name("api.")
		admin.Get("/a", home).Name("a")
		api.Get("/b", home).Name("a")
		admin, api = api, admin
		admin.Get("/c", home).Name("b")
		api.Get("/d", home).Name("a")       // want `the name "admin\.a" already belongs to GET /a(?<hint> \(the router starts each name with "admin\."\))$`
		route.Get("/e", home).Name("api.b") // want `the name "api\.b" already belongs to GET /c`
	},
	func(route *routing.Router) {
		var admin *routing.Router
		admin = route.Name("admin.")
		admin.Get("/a", home).Name("a")
		route.Get("/b", home).Name("admin.a") // want `the name "admin\.a" already belongs to GET /a`
	},

	// A return in a literal leaves only the literal.
	func(route *routing.Router) {
		route.Get("/a", home).Name("a")
		var zero = func() int { return 0 }
		zero()
		route.Get("/b", home).Name("a") // want `the name "a" already belongs to GET /a`
	},

	// The literal that a group is given runs where it is.
	func(route *routing.Router) {
		route.Get("/users", home).Name("admin.users")
		route.Prefix("/admin").Name("admin.").Group(func(admin *routing.Router) {
			admin.Get("/users", home).Name("users") // want `the name "admin\.users" already belongs to GET /users(?<hint> \(the router starts each name with "admin\."\))$`
			admin.Get("/posts", home).Name("posts")
			admin.Name("posts.").Group((func(route *routing.Router) {
				route.Get("/posts/{post}", home).Name("show")
			}))
		})
		route.Get("/posts", home).Name("admin.posts")             // want `the name "admin\.posts" already belongs to GET /admin/posts`
		route.Get("/posts/{post}", home).Name("admin.posts.show") // want `the name "admin\.posts\.show" already belongs to GET /admin/posts/{post}`
	},
	func(route *routing.Router) {
		var admin *routing.Router
		route.Group(func(*routing.Router) {
			admin = route.Name("admin.")
		})
		admin.Get("/a", home).Name("a")
		route.Get("/b", home).Name("admin.a") // want `the name "admin\.a" already belongs to GET /a`
	},

	// A router that the analyzer can't read is one of its own.
	func(route *routing.Router) {
		admin := route.Domain(domain)
		admin.Get("/a", home).Name("a")
		admin.Get("/b", home).Name("a") // want `the name "a" already belongs to GET /a`
	},
	func(route *routing.Router) {
		route.Get("/a", home).Name("a")
		route.Prefix(prefix).Name(names).Group(func(route *routing.Router) {
			route.Get("/b", home).Name("a")
			route.Get("/c", home).Name("a") // want `the name "a" already belongs to GET /b`
		})
	},
	func(route *routing.Router) {
		other := routing.New()
		other.Get("/a", home).Name("a")
		route.Get("/b", home).Name("a")
	},

	// A function in another call or statement, such as Middleware's, has its
	// own routers.
	func(route *routing.Router) {
		if debug {
			route.Group(func(route *routing.Router) {
				route.Get("/a", home).Name("a")
				route.Get("/b", home).Name("a") // want `the name "a" already belongs to GET /a`
			})
		}
	},
}

// A site has the methods of the router that it embeds.
type site struct{ *routing.Router }

func (s *site) enter() { s.Router = s.Prefix("/admin").Name("admin.") }

// Fine are the cases where only one of the routes is registered, or on
// another router than it seems.
var Fine = []Case{
	func(route *routing.Router) {
		if debug {
			route.Get("/a", home).Name("a")
		} else {
			route.Get("/b", home).Name("a")
		}
	},
	func(route *routing.Router) {
		if debug {
			route.Get("/a", home).Name("a")
			return
		}
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		route.Group(func(route *routing.Router) {
			if debug {
				return
			}
			route.Get("/a", home).Name("a")
		})
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		route.Group(func(route *routing.Router) {
			{
				if debug {
					goto done
				}
			}
			route.Get("/a", home).Name("a")
		done:
		})
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		register := func() { route.Get("/a", home).Name("a") }
		if !debug {
			register()
		}
		route.Get("/b", home).Name("a")
	},

	// Something else than the statements the analyzer follows sets the
	// variable.
	func(route *routing.Router) {
		admin := route
		if debug {
			admin = route.Name("admin.")
		}
		admin.Get("/a", home).Name("a")
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		admin := route
		for _, admin = range []*routing.Router{route.Name("admin.")} {
		}
		admin.Get("/a", home).Name("a")
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		admin := route
		set(&admin, route.Name("admin."))
		admin.Get("/a", home).Name("a")
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		admin := route
		set := func() { admin = route.Name("admin.") }
		set()
		admin.Get("/a", home).Name("a")
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		admin := route
		run(func() { admin = route.Name("admin.") })
		admin.Get("/a", home).Name("a")
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		admin := route
		_ = run(func() { admin = route.Name("admin.") })
		admin.Get("/a", home).Name("a")
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		admin := route
		admin.Middleware(ran(func() { admin = route.Name("admin.") })).Group(func(*routing.Router) {})
		admin.Get("/a", home).Name("a")
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		admin := route
		route.Group(func(route *routing.Router) {
			if !debug {
				return
			}
			admin = route.Name("admin.")
		})
		admin.Get("/a", home).Name("a")
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		admin := route
		admin, _ = two(route.Name("admin."))
		admin.Get("/a", home).Name("a")
		route.Get("/b", home).Name("a")
	},
	// A struct's router changes without a change of the struct's variable.
	func(route *routing.Router) {
		s := site{route}
		s.Get("/", home).Name("index")
		s.Router = s.Router.Prefix("/admin").Name("admin.")
		s.Get("/", home).Name("index")
	},
	func(route *routing.Router) {
		s := &site{route}
		s.Get("/", home).Name("index")
		s.enter()
		s.Get("/", home).Name("index")
	},
	func(route *routing.Router) {
		s := site{route}
		admin := s.Name("admin.")
		admin.Get("/a", home).Name("a")
		s.Router = admin
		s.Name("b.").Get("/b", home).Name("a")
		s.Get("/c", home).Name("b")
	},
	func(route *routing.Router) {
		shared = route
		rename()
		shared.Get("/a", home).Name("a")
		route.Get("/b", home).Name("a")
	},
}

// Rejected are the cases where the framework rejects the first route in
// words that the analyzer doesn't report, and so doesn't keep its name.
var Rejected = []Case{
	func(route *routing.Router) {
		route.Get("/a", nil).Name("a")
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		team := route.Prefix("/{team}")
		team.Get("/{team}", home).Name("a")
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		route.Get("/a/../b", home).Name("a")
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		route.Get("/a", home).Name("a").Where("id", routing.Number)
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		route.Redirect("/a", "/{id}").Name("a")
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		route.Domain("https://example.com").Get("/a", home).Name("a")
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		route.Domain("{user-id}.example.com").Get("/a", home).Name("a")
		route.Get("/b", home).Name("a")
	},
	func(route *routing.Router) {
		route.Domain("{user}.example.com").Get("/a/{user}", home).Name("a")
		route.Get("/b", home).Name("a")
	},
}
