// Command signer signs a link to its own route, which nothing checks.
package main

import (
	"context"
	"time"

	"go.laravel.com/routing"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	// A text of another module has the word signature, and checks no link.
	_ "github.com/gabriel-vasile/mimetype"
)

func ok(*web.Request) *web.Response { return web.NoContent() }

func main() {
	route := routing.New()
	route.Get("/invitations/{user}", ok).Name("invitations.accept")
	g := &urls.Generator{}
	g.SignedRoute("invitations.accept", "user", 1)                 // want `this signed link is never checked, since nothing in the program verifies a signature: add middleware\.ValidateSignature\{\} to the route "invitations\.accept", or call Request\.HasValidSignature in its handler`
	g.TemporarySignedRoute("invitations.accept", 0)                // want `this signed link is never checked`
	g.TemporarySignedRouteUntil("invitations.accept", time.Time{}) // want `this signed link is never checked`
	spread := func() (context.Context, string) { return context.Background(), "invitations.accept" }
	urls.SignedRoute(spread())
}
