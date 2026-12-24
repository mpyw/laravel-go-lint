package admin

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
)

// stub registers a route of the name that the program's router gives it.
func stub(route *routing.Router, _ *config.Config) {
	route.Get("/admin/users", show).Name("admin.users.index")
}
