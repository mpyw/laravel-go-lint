// Package conflict holds the cases of two routes that http.ServeMux can't
// hold together. The oracle runs them as it runs those of package table,
// which holds the cases of how the routes are read. The words are those of
// net/http.
package conflict

import (
	"net/http"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/route/table"
)

func home(*web.Request) *web.Response { return web.NoContent() }

// Paths are the cases of two paths of one method.
var Paths = []table.Case{
	func(route *routing.Router) {
		route.Get("/users/{user}", home)
		route.Get("/users/{id}", home) // want `pattern "GET /users/{id}" conflicts with pattern "GET /users/{user}": GET /users/{id} matches the same requests as GET /users/{user}$`
	},
	func(route *routing.Router) {
		route.Get("/teams/{team}/new", home)
		route.Get("/teams/all/{view}", home) // want `pattern "GET /teams/all/{view}" conflicts with pattern "GET /teams/{team}/new": GET /teams/all/{view} and GET /teams/{team}/new both match some paths, like "/teams/all/new"\. But neither is more specific than the other\. GET /teams/all/{view} matches "/teams/all/view", but GET /teams/{team}/new doesn't\. GET /teams/{team}/new matches "/teams/team/new", but GET /teams/all/{view} doesn't\.`
	},
	// An optional parameter makes two paths.
	func(route *routing.Router) {
		route.Get("/posts", home)
		route.Get("/posts/{page?}", home) // want `pattern "GET /posts" conflicts with pattern "GET /posts": GET /posts matches the same requests as GET /posts(?<hint> \(/posts/{page\?} answers /posts too: write it without a \?, or delete the other route\))$`
	},
	func(route *routing.Router) {
		route.Get("/{page?}", home)
		route.Get("/", home) // want `pattern "GET /{\$}" conflicts with pattern "GET /{\$}": GET /{\$} matches the same requests as GET /{\$}(?<hint> \(/{page\?} answers / too: write it without a \?, or delete the other route\))$`
	},
	// The mux holds the paths of a route up to the first that it refuses.
	func(route *routing.Router) {
		route.Get("/posts", home)
		route.Get("/posts/{page?}", home) // want `pattern "GET /posts" conflicts with pattern "GET /posts": GET /posts matches the same requests as GET /posts(?<hint> \(/posts/{page\?} answers /posts too: write it without a \?, or delete the other route\))$`
		route.Get("/posts/{id}", home)    // want `pattern "GET /posts/{id}" conflicts with pattern "GET /posts/{page}": GET /posts/{id} matches the same requests as GET /posts/{page}`
	},
	func(route *routing.Router) {
		route.Get("/files/{path...}", home)
		route.Get("/files/{rest...}", home) // want `pattern "GET /files/{rest\.\.\.}" conflicts with pattern "GET /files/{path\.\.\.}": GET /files/{rest\.\.\.} matches the same requests as GET /files/{path\.\.\.}`
	},
	// The other route may be the one with the optional parameter, or have fewer methods.
	func(route *routing.Router) {
		route.Get("/posts/{page?}", home)
		route.Get("/posts", home) // want `pattern "GET /posts" conflicts with pattern "GET /posts": GET /posts matches the same requests as GET /posts(?<hint> \(/posts/{page\?} answers /posts too: write it without a \?, or delete the other route\))$`
	},
	func(route *routing.Router) {
		route.Get("/a/{x}", home)
		route.Prefix("/a").Get("/{b?}/{c?}", home) // want `pattern "GET /a/{b}" conflicts with pattern "GET /a/{x}": GET /a/{b} matches the same requests as GET /a/{x}(?<hint> \(/a/{b\?}/{c\?} answers /a/{b} too: write it without a \?, or delete the other route\))$`
	},
	func(route *routing.Router) {
		route.Match([]string{http.MethodPost, http.MethodGet}, "/posts", home)
		route.Get("/posts/{page?}", home) // want `pattern "GET /posts" conflicts with pattern "GET /posts": GET /posts matches the same requests as GET /posts$`
	},
	// To delete a route that has a ? too would leave its other path without one.
	func(route *routing.Router) {
		route.Get("/posts/{page?}", home)
		route.Get("/posts/{slug}/{tab?}", home) // want `pattern "GET /posts/{slug}" conflicts with pattern "GET /posts/{page}": GET /posts/{slug} matches the same requests as GET /posts/{page}(?<hint> \(/posts/{slug}/{tab\?} answers /posts/{slug} too: write it without a \?\))$`
	},
	func(route *routing.Router) {
		route.Get("/posts/{page?}", home)
		route.Get("/posts/{slug}/{tab}", home)
	},
	// Only the two in conflict have a hint, and only when they are the same without a ?.
	func(route *routing.Router) {
		route.Get("/a/{x?}", home)
		route.Get("/b", home)
		route.Get("/b", home) // want `pattern "GET /b" conflicts with pattern "GET /b": GET /b matches the same requests as GET /b$`
	},
	func(route *routing.Router) {
		route.Get("/{w}/b", home)
		route.Get("/a/{x}/{z?}", home) // want `pattern "GET /a/{x}" conflicts with pattern "GET /{w}/b": GET /a/{x} and GET /{w}/b both match some paths, like "/a/b"\. But neither is more specific than the other\. GET /a/{x} matches "/a/x", but GET /{w}/b doesn't\. GET /{w}/b matches "/w/b", but GET /a/{x} doesn't\.$`
	},
	// What the hints say.
	func(route *routing.Router) {
		route.Get("/posts", home)
		route.Get("/posts/{page}", home)
		route.Get("/teams/{page?}", home)
		route.Get("/a/{x}", home)
		route.Get("/a/{b}/{c}", home)
	},
	// The framework joins the prefixes, and drops the field of a parameter.
	func(route *routing.Router) {
		route.Prefix("/admin").Get("/posts/{post:slug}", home)
		route.Prefix("admin/").Prefix("posts").Get("{id}", home) // want `pattern "GET /admin/posts/{id}" conflicts with pattern "GET /admin/posts/{post}": GET /admin/posts/{id} matches the same requests as GET /admin/posts/{post}`
	},

	// The more specific path wins.
	func(route *routing.Router) {
		route.Get("/users/{user}", home)
		route.Get("/users/new", home)
		route.Get("/users/{path...}", home)
		route.Get("/users/{user}/edit", home)
		route.Get("/users", home)
		route.Get("/{path...}", home)
		route.Get("/", home)
	},
}

// Methods are the cases of two methods.
var Methods = []table.Case{
	// Another method is another route, and a method wins over every method.
	// A GET route answers HEAD requests, and a HEAD route wins over it.
	func(route *routing.Router) {
		route.Get("/a", home)
		route.Post("/a", home)
		route.Match([]string{http.MethodHead}, "/a", home)
		route.Any("/a", home)
		route.Match([]string{http.MethodPut, http.MethodPatch}, "/a", home)
		route.Fallback(home)
		route.Prefix("/other").Fallback(home)
	},
	func(route *routing.Router) {
		route.Any("/a", home)
		route.Redirect("/a", "/b") // want `pattern "/a" conflicts with pattern "/a": /a matches the same requests as /a`
	},
	func(route *routing.Router) {
		route.Post("/a", home)
		route.Match([]string{"put", "post"}, "/a", home) // want `pattern "POST /a" conflicts with pattern "POST /a": POST /a matches the same requests as POST /a`
		route.Put("/a", home)                            // want `pattern "PUT /a" conflicts with pattern "PUT /a": PUT /a matches the same requests as PUT /a`
	},
	// Of several, http.ServeMux names one with a {name...} first.
	func(route *routing.Router) {
		route.Get("/a/{x}", home)
		route.Post("/a/{rest...}", home)
		route.Any("/a/b", home) // want `pattern "/a/b" conflicts with pattern "POST /a/{rest\.\.\.}": /a/b matches more methods than POST /a/{rest\.\.\.}, but has a more specific path pattern`
	},
	func(route *routing.Router) {
		route.Get("/{x}", home)
		route.Get("/{x}/{rest...}", home)
		route.Match([]string{http.MethodHead}, "/{path...}", home) // want `pattern "HEAD /{path\.\.\.}" conflicts with pattern "GET /{x}/{rest\.\.\.}": HEAD /{path\.\.\.} matches fewer methods than GET /{x}/{rest\.\.\.}, but has a more general path pattern`
	},
	// A route may conflict with itself.
	func(route *routing.Router) {
		route.Match([]string{"get", "GET"}, "/a", home) // want `pattern "GET /a" conflicts with pattern "GET /a": GET /a matches the same requests as GET /a`
	},
	// One has fewer methods, and the other a more specific path.
	func(route *routing.Router) {
		route.Redirect("/old", "/new")
		route.Get("/{path...}", home) // want `pattern "GET /{path\.\.\.}" conflicts with pattern "/old": GET /{path\.\.\.} matches fewer methods than /old, but has a more general path pattern(?<hint> \(the redirect at /old answers every method, not only GET\))$`
	},
	func(route *routing.Router) {
		route.Get("/posts/{post}", home)
		route.PermanentRedirect("/posts/old", "/posts") // want `pattern "/posts/old" conflicts with pattern "GET /posts/{post}": /posts/old matches more methods than GET /posts/{post}, but has a more specific path pattern(?<hint> \(the redirect at /posts/old answers every method, not only GET\))$`
	},
	func(route *routing.Router) {
		route.Redirect("/a/{x}/new", "/a")
		route.Get("/a/b/{y}", home) // want `pattern "GET /a/b/{y}" conflicts with pattern "/a/{x}/new": GET /a/b/{y} and /a/{x}/new both match some paths, like "/a/b/new"\. But neither is more specific than the other\. GET /a/b/{y} matches "/a/b/y", but /a/{x}/new doesn't\. /a/{x}/new matches "/a/x/new", but GET /a/b/{y} doesn't\.$`
	},
	// A redirect that answers only GET, and a fallback, stand beside the others.
	func(route *routing.Router) {
		route.Get("/old", func(*web.Request) *web.Response { return web.Redirect("/new") })
		route.Get("/{path...}", home)
	},
	func(route *routing.Router) {
		route.Redirect("/old", "/new")
		route.Fallback(home)
	},
	func(route *routing.Router) {
		route.Get("/posts/{post}", home)
		route.Any("/posts/new", home) // want `pattern "/posts/new" conflicts with pattern "GET /posts/{post}": /posts/new matches more methods than GET /posts/{post}, but has a more specific path pattern$`
	},
	func(route *routing.Router) {
		route.Match([]string{http.MethodHead}, "/posts/{post}", home)
		route.Get("/posts/new", home) // want `pattern "GET /posts/new" conflicts with pattern "HEAD /posts/{post}": GET /posts/new matches more methods than HEAD /posts/{post}, but has a more specific path pattern`
	},
}

// Hosts are the cases of domains, each of which has a mux of its own.
var Hosts = []table.Case{
	func(route *routing.Router) {
		route.Get("/users/{user}", home)
		route.Domain("admin.example.com").Get("/users/{id}", home)
		route.Domain("{account}.example.com").Get("/users/{name}", home)
	},
	func(route *routing.Router) {
		admin := route.Domain("admin.example.com")
		admin.Get("/users/{user}", home)
		route.Domain("other.example.com").Domain("admin.example.com").Get("/users/{id}", home) // want `pattern "GET /users/{id}" conflicts with pattern "GET /users/{user}": GET /users/{id} matches the same requests as GET /users/{user}`
	},
	// The router may have a domain, which this drops.
	func(route *routing.Router) {
		route.Get("/users/{user}", home)
		route.Domain("").Get("/users/{id}", home)
	},
}

// Names are the cases of a name beside a conflict. The framework gives one
// problem of a route, and a route with one doesn't hold its name.
var Names = []table.Case{
	func(route *routing.Router) {
		route.Get("/users/{user}", home).Name("users.show")
		route.Get("/users/{id}", home).Name("users.show")  // want `pattern "GET /users/{id}" conflicts with pattern "GET /users/{user}": GET /users/{id} matches the same requests as GET /users/{user}`
		route.Get("/people/{id}", home).Name("users.show") // want `the name "users\.show" already belongs to GET /users/{user}`
	},
	func(route *routing.Router) {
		route.Get("/users/{user}", home)
		route.Get("/users/{id}", home).Name("users.show") // want `pattern "GET /users/{id}" conflicts with pattern "GET /users/{user}": GET /users/{id} matches the same requests as GET /users/{user}`
		route.Get("/people/{id}", home).Name("users.show")
	},
}

// Depends are the cases that the framework accepts under a prefix, which the
// analyzer can't see, and rejects without one. A router without a prefix
// answers only "/" with the path "/", which /{path...} matches too. Under
// /api, the path is /api, which /api/{path...} doesn't match.
var Depends = []table.Case{
	func(route *routing.Router) {
		route.Any("/", home)
		route.Get("/{path...}", home)
	},
	func(route *routing.Router) {
		route.Any("/", home).Name("home")
		route.Get("/{path...}", home).Name("page")
		route.Get("/a", home).Name("page")
	},
	func(route *routing.Router) {
		route.Any("/", home).Name("home")
		route.Get("/{path...}", home).Name("home")
	},
	func(route *routing.Router) {
		route.Get("/", home)
		route.Match([]string{http.MethodHead, http.MethodPost}, "/{path...}", home)
		route.Post("/{rest...}", home).Name("a")
		route.Get("/a", home).Name("a")
	},
}

// Varying are the cases where a route conflicts with several, and which one
// http.ServeMux names depends on the run, or on the prefix.
var Varying = []table.Case{
	// The path has only parameters, so each run may name another. The
	// analyzer names the first.
	func(route *routing.Router) {
		route.Redirect("/old", "/new")
		route.Redirect("/older", "/new")
		route.Redirect("/oldest/of/all", "/new")
		route.Get("/{path...}", home) // want `pattern "GET /{path\.\.\.}" conflicts with pattern "/old": GET /{path\.\.\.} matches fewer methods than /old, but has a more general path pattern(?<hint> \(the redirect at /old answers every method, not only GET\))$`
	},
	// Without a prefix, it names the one with the same first segment.
	func(route *routing.Router) {
		route.Get("/{x}/b", home)
		route.Post("/a/{y}", home)
		route.Any("/a/b", home) // want `pattern "/a/b" conflicts with pattern "POST /a/{y}": /a/b matches more methods than POST /a/{y}, but has a more specific path pattern`
	},
}
