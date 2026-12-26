package main

import (
	"testing"

	"go.laravel.com/urls"

	"example.com/app/route/signed/signedlinks"
)

// A package that only a test imports is no part of the program, and neither are its links.
var _ = signedlinks.Routes

// A test may sign a link to try it.
func TestLink(t *testing.T) {
	_, _ = urls.SignedRoute(t.Context(), "invitations.accept")
}
