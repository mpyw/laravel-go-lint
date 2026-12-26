// Command either starts one of two applications.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/session/shared/kernel"
)

func main() {
	if kernel.Version == "1" {
		laravel.Run(laravel.Options{Middleware: kernel.Middleware})
	}
	laravel.Run(laravel.Options{Routes: laravel.Routes{Web: kernel.Routes}})
}
