package main

import (
	"testing"

	"go.laravel.com/urls"
)

// A test may sign a link to try it.
func TestLink(t *testing.T) {
	_, _ = urls.SignedRoute(t.Context(), "invitations.accept")
}
