// Package without takes the later guard out of one route of a group.
package without

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/auth/guards/people"
)

// Routes has a route that logs in a people.User.
func Routes(route *routing.Router, handler func(*web.Request) *web.Response) {
	group := route.Middleware(auth.Session[people.User]{}, auth.Session[people.Admin]{})
	group.Get("/admin", handler)
	group.Without(auth.Session[people.Admin]{}).Get("/user", handler)
}
