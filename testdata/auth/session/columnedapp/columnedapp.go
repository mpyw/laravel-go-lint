// Command columnedapp is the program of package columned.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/session/columned"
)

func main() {
	laravel.Run(laravel.Options{Middleware: columned.Middleware, Routes: laravel.Routes{Web: columned.Routes}})
}
