package outside

import (
	"testing"

	"go.laravel.com/routing"
)

// A test may leave a group to show what the group does.
func TestOutside(*testing.T) {
	route := routing.New()
	route.Middleware(guard{}).Group(func(admin *routing.Router) {
		route.Get("/users", ok)
	})
}
