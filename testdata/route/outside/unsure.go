package outside

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

var prefix = "/admin"

// Right registers routes that are where they are meant to be.
func Right(route, api *routing.Router, guards []web.Middleware) {
	// On the group's router, under its own name and under the same one.
	route.Prefix("/admin").Middleware(guard{}).Group(func(admin *routing.Router) {
		admin.Get("/", ok)
	})
	route.Prefix("/area").Middleware(guard{}).Group(func(route *routing.Router) {
		route.Get("/", ok)
	})
	// The group adds no middleware, prefix, or domain that a route could lose.
	route.Group(func(same *routing.Router) {
		route.Get("/a", ok)
	})
	route.Name("admin.").JSON().Precognitive().Without(guard{}).Group(func(named *routing.Router) {
		route.Get("/b", ok)
	})
	route.Prefix("/").Domain("").Middleware().Group(func(empty *routing.Router) {
		route.Get("/c", ok)
	})
	// What the prefix and the middleware are isn't known, and may be nothing.
	route.Prefix(prefix).Middleware(guards...).Group(func(unknown *routing.Router) {
		route.Get("/d", ok)
	})
	// Another router than the one that the group's is derived from.
	route.Middleware(guard{}).Group(func(guarded *routing.Router) {
		api.Get("/e", ok)
	})
	public := route
	route.Middleware(guard{}).Group(func(guarded *routing.Router) {
		public.Get("/f", ok)
	})
	// Left out of the group on purpose.
	route.Middleware(guard{}).Group(func(*routing.Router) {
		route.Get("/g", ok)
	})
	route.Middleware(guard{}).Group(func(_ *routing.Router) {
		route.Get("/h", ok)
	})
	// An old path and the answer to every other may stand beside the group.
	route.Prefix("/old").Group(func(admin *routing.Router) {
		admin.Get("/", ok)
		route.Redirect("/old-admin", "/admin")
		route.PermanentRedirect("/older-admin", "/admin")
		route.Fallback(ok)
	})
	// The route says itself what it has.
	route.Middleware(guard{}).Group(func(guarded *routing.Router) {
		route.Prefix("/i").Get("/", ok)
		route.Without(guard{}).Post("/j", ok)
	})
	// The route adds a middleware itself that is the group's, or may be.
	route.Middleware(guard{}).Group(func(guarded *routing.Router) {
		route.Get("/m", ok).Middleware(guard{}).Name("m")
		route.Get("/n", ok).Middleware(guards...)
		route.Get("/o", ok).Middleware(guards[0])
		kept := route.Get("/p", ok)
		keep(kept)
	})
	route.Middleware(guards[0]).Group(func(guarded *routing.Router) {
		route.Get("/q", ok).Middleware(guard{})
	})
	// A handler runs later, and is left alone.
	route.Middleware(guard{}).Group(func(guarded *routing.Router) {
		guarded.Get("/k", func(r *web.Request) *web.Response {
			route.Get("/l", ok)

			return ok(r)
		})
	})
}

// Changed has a router that starts as another than the group is called with.
func Changed(route *routing.Router, debug bool) {
	admin := route.Middleware(guard{})
	if debug {
		admin = route
	}
	admin.Group(func(inner *routing.Router) {
		route.Get("/a", ok)
	})
}

// Replaced sets the outer router to the group's, in the group.
func Replaced(route *routing.Router) {
	route.Middleware(guard{}).Group(func(inner *routing.Router) {
		route = inner
		route.Get("/b", ok)
	})
}

// Swapped sets the group's router to the outer one, in the group.
func Swapped(route *routing.Router, debug bool) {
	route.Middleware(guard{}).Group(func(inner *routing.Router) {
		if debug {
			inner = route
		}
		route.Get("/c", ok)
	})
}

// Reused sets the outer router again after the group's is derived from it.
func Reused(route, api *routing.Router) {
	outer := api
	derived := outer.Middleware(guard{})
	outer = route
	derived.Group(func(inner *routing.Router) {
		outer.Get("/d", ok)
	})
}

type section struct{ router *routing.Router }

// Unfollowed has groups of routers that no value in the function shows.
func Unfollowed(route *routing.Router, s section, make func() *routing.Router) {
	s.router.Middleware(guard{}).Group(func(inner *routing.Router) {
		route.Get("/a", ok)
	})
	make().Middleware(guard{}).Group(func(inner *routing.Router) {
		route.Get("/b", ok)
	})
	register := func(inner *routing.Router) { route.Get("/c", ok) }
	route.Middleware(guard{}).Group(register)
	var later *routing.Router
	later = route.Middleware(guard{})
	later.Group(func(inner *routing.Router) {
		route.Get("/d", ok)
	})
}

type holder struct{ *routing.Router }

// Named registers with a method expression, whose receiver is an argument, and
// has a router that starts as nil.
func Named(route *routing.Router) {
	route.Middleware(guard{}).Group(func(inner *routing.Router) {
		holder.Get(holder{route}, "/a", ok)
	})
	var none *routing.Router = nil
	none.Middleware(guard{}).Group(func(inner *routing.Router) {
		route.Get("/b", ok)
	})
}

func keep(route *routing.Route) { route.Middleware(guard{}) }
