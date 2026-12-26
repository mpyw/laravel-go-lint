// Command site gives package kernel the provider that it needs.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/session/shared/kernel"
)

func main() {
	laravel.Run(laravel.Options{
		Middleware: kernel.Middleware,
		Routes:     laravel.Routes{Web: kernel.Routes},
		Users:      []laravel.UserProvider{laravel.Users[kernel.Member](kernel.Verifier{})},
	})
}
