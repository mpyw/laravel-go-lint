package unanswered

import (
	"testing"

	"go.laravel.com/routing"
)

// A test may ask for a route that nothing reaches, and for a second fallback.
func TestNothing(t *testing.T) {
	routing.New().Get("/posts/{post}", ok).Where("post", routing.In())
	route := routing.New()
	route.Fallback(created)
	route.Fallback(accepted)
}
