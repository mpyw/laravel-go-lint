// Command element has a provider that a function makes.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/session/shared/kernel"
)

func main() {
	laravel.Run(laravel.Options{Middleware: kernel.Middleware, Routes: laravel.Routes{Web: kernel.Routes}, Users: []laravel.UserProvider{provider}})

}

var provider = laravel.Users[kernel.Member](kernel.Verifier{})
