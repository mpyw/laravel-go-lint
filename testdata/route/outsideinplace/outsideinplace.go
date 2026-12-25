// Package outsideinplace changes a router through its pointer, so that the
// router of a variable may be other than what its value shows.
package outsideinplace

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func ok(*web.Request) *web.Response { return web.NoContent() }

// Routes makes the group's router the outer one before the group is called.
func Routes(route *routing.Router) {
	admin := route.Prefix("/admin")
	*admin = *route
	admin.Group(func(inner *routing.Router) {
		route.Get("/users", ok)
	})
}
