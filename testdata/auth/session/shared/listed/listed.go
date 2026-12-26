// Command listed has a list of providers that it doesn't write out.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/session/shared/kernel"
)

func main() {
	laravel.Run(laravel.Options{Middleware: kernel.Middleware, Routes: laravel.Routes{Web: kernel.Routes}, Users: users()})

}

func users() []laravel.UserProvider {
	return []laravel.UserProvider{laravel.Users[kernel.Member](kernel.Verifier{})}
}
