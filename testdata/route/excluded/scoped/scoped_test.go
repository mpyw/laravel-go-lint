package scoped

import (
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/routing"
)

// A test may show what Without takes off.
func TestWithout(t *testing.T) {
	routing.New().Get("/page", page).Middleware(auth.RequireScopes("write")).Without(auth.RequireScopes("read"))
}
