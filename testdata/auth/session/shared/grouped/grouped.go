// Command grouped has its routes and options in values that it doesn't write out.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/session/shared/kernel"
)

func main() {
	laravel.Run(options())
}

var table = laravel.Routes{Web: kernel.Routes}

func options() laravel.Options {
	return laravel.Options{Middleware: kernel.Middleware, Routes: table}
}
