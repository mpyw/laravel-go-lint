// Command stacksapp is an application with the middleware of package stacked.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/guards/stacked"
)

func main() {
	laravel.Run(laravel.Options{
		Middleware: stacked.Middleware, // want `auth\.Session\[people\.User\] logs no one in on m\.Web, since auth\.Session\[people\.Admin\] runs after it and takes its place: keep one of them \(auth\.Session at example\.com/app/auth/guards/stacked/stacked\.go:14\)`
	})
}
