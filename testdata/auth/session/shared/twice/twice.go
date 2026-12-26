// Command twice starts an application through a variable too.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/session/shared/kernel"
)

func main() {
	start := laravel.Run
	start(kernel.Provided())
	laravel.Run(laravel.Options{Middleware: kernel.Middleware, Routes: laravel.Routes{Web: kernel.Routes}})
}
