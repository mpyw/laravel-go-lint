// Command changed gives the options of another package a provider before it runs them.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/session/shared/kernel"
)

func main() {
	options := kernel.Unprovided()
	options.Users = []laravel.UserProvider{laravel.Users[kernel.Member](kernel.Verifier{})}
	laravel.Run(options)
}
