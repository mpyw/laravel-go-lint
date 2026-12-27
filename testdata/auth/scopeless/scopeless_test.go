package scopeless

import (
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/routing"
)

// A test may show what a check without a scope does.
func TestOpen(t *testing.T) { routing.New().Middleware(auth.RequireScopes()).Get("/page", page) }
