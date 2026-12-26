// Command appended adds its provider to options that another package begins.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/session/shared/kernel"
)

func main() {
	options := kernel.Options()
	options.Routes.Web = kernel.Routes
	options.Users = append(options.Users, laravel.Users[kernel.Member](kernel.Verifier{}))
	laravel.Run(options)
}
