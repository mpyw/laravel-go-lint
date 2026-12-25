package unanswered

import (
	"testing"

	"go.laravel.com/routing"
)

// A test may ask for a route that nothing reaches.
func TestNothing(t *testing.T) {
	routing.New().Get("/posts/{post}", ok).Where("post", routing.In())
}
