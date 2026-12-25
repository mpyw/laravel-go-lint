// Package outside holds routes that the function of a group registers on the
// router outside its group, so that they have none of the group's middleware,
// prefix, and domain. The oracle sends each case of Cases a request without
// what the guard asks for, at the path that the route has.
package outside

import (
	"net/http"

	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func ok(*web.Request) *web.Response { return web.NoContent() }

// guard answers 401 for every request, so that a 204 shows a route without it.
type guard struct{}

func (guard) Handle(*web.Request, web.Next) *web.Response {
	return web.NoContent().WithStatus(http.StatusUnauthorized)
}

// A Case registers routes, and is sent a GET of URL, which gets Status.
type Case struct {
	Routes func(route *routing.Router)
	URL    string
	Status int
}

// Cases are the cases that the oracle runs.
var Cases = []Case{
	{func(route *routing.Router) {
		route.Prefix("/admin").Middleware(guard{}).Group(func(admin *routing.Router) {
			admin.Get("/", ok)
			route.Get("/users", ok) // want `this route gets none of the group's prefix and middleware, since it is registered on route, not on admin: register on admin, or move this out of the Group`
		})
	}, "/users", 204},
	{func(route *routing.Router) {
		route.Middleware(guard{}).Group(func(admin *routing.Router) {
			route.Get("/users", ok) // want `this route gets none of the group's middleware, since it is registered on route, not on admin: register on admin, or move this out of the Group`
		})
	}, "/users", 204},
	{func(route *routing.Router) {
		route.Prefix("/admin").Group(func(admin *routing.Router) {
			route.Match([]string{http.MethodGet}, "/users", ok) // want `this route gets none of the group's prefix, since it is registered on route, not on admin: register on admin, or move this out of the Group`
		})
	}, "/users", 204},
	{func(route *routing.Router) {
		route.Domain("admin.example.com").Middleware(guard{}).Group(func(admin *routing.Router) {
			route.Get("/users", ok) // want `this route gets none of the group's domain and middleware, since it is registered on route, not on admin: register on admin, or move this out of the Group`
		})
	}, "/users", 204},
	{func(route *routing.Router) {
		admin := route.Prefix("/admin")
		guarded := admin.Middleware(guard{})
		guarded.Group(func(inner *routing.Router) {
			route.Get("/users", ok) // want `this route gets none of the group's prefix and middleware, since it is registered on route, not on inner: register on inner, or move this out of the Group`
		})
	}, "/users", 204},
	{func(route *routing.Router) {
		var admin = route.Middleware(guard{})
		admin.Group(func(inner *routing.Router) {
			if len(prefix) > 0 {
				route.Any("/users", ok) // want `this route gets none of the group's middleware, since it is registered on route, not on inner: register on inner, or move this out of the Group`
			}
		})
	}, "/users", 204},
	{func(route *routing.Router) {
		route.Prefix("/admin").Group(func(admin *routing.Router) {
			admin.Middleware(guard{}).Group(func(inner *routing.Router) {
				route.Get("/users", ok) // want `this route gets none of the group's prefix and middleware, since it is registered on route, not on inner: register on inner, or move this out of the Group`
				admin.Get("/roles", ok) // want `this route gets none of the group's middleware, since it is registered on admin, not on inner: register on inner, or move this out of the Group`
			})
		})
	}, "/admin/roles", 204},
	{func(route *routing.Router) {
		route.Middleware(guard{}).Group(func(admin *routing.Router) {
			route.Resource("posts", routing.Resource{Index: ok})    // want `these routes get none of the group's middleware, since they are registered on route, not on admin: register on admin, or move this out of the Group`
			route.Singleton("profile", routing.Singleton{Show: ok}) // want `these routes get none of the group's middleware, since they are registered on route, not on admin: register on admin, or move this out of the Group`
		})
	}, "/posts", 204},
	{func(route *routing.Router) {
		// Another middleware of the route's own doesn't stand for the group's.
		route.Middleware(guard{}).Group(func(admin *routing.Router) {
			route.Get("/users", ok).Middleware(middleware.TrimStrings{}) // want `this route gets none of the group's middleware, since it is registered on route, not on admin: register on admin, or move this out of the Group`
		})
	}, "/users", 204},
	{func(route *routing.Router) {
		// No report: the route has the guard itself, and answers as the group's.
		route.Prefix("/admin").Middleware(guard{}).Group(func(admin *routing.Router) {
			route.Get("/users", ok).Name("users").Middleware(&guard{})
		})
	}, "/users", 401},
}
