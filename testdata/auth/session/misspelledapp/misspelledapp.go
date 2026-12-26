// Command misspelledapp is the program of package misspelled.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/session/misspelled"
)

func main() { // want `Member has no column "handel": its columns are id, handle(?<hint> \(did you mean "handle"\?\) \(auth\.Session at example\.com/app/auth/session/misspelled/misspelled\.go:25\))$`
	laravel.Run(laravel.Options{Middleware: misspelled.Middleware, Routes: laravel.Routes{Web: misspelled.Routes}})
}
