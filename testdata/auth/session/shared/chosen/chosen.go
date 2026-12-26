// Command chosen starts its application in a generic function, whose provider is for a type
// that the caller chooses.
package main

import (
	"go.laravel.com"
	"go.laravel.com/auth"

	"example.com/app/auth/session/shared/kernel"
)

func main() { start[kernel.Member](kernel.Verifier{}) }

func start[U auth.Authenticatable, P auth.Users[U]](users P) {
	laravel.Run(laravel.Options{
		Middleware: kernel.Middleware,
		Routes:     laravel.Routes{Web: kernel.Routes},
		Users:      []laravel.UserProvider{laravel.Users[U](users)},
	})
}
