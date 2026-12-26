// Command singleapp is an application with the middleware of package single.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/guards/single"
)

func main() {
	laravel.Run(laravel.Options{
		Middleware: single.Tokens, // want `^API authentication needs a single auth\.Session in the web middleware group(?<hint> \(keep one of them\) \(auth\.Session at example\.com/app/auth/guards/single/single\.go:35\))$`
	})
}
