// Command worker starts an application without guards and routes.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/session/shared/kernel"
)

func main() {
	laravel.Run(laravel.Options{})
	println(kernel.Version)
}
