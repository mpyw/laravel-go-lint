// Command unkeyedapp is the program of package unkeyed.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/session/unkeyed"
)

func main() { // want `Member has no column "id": its columns are member_id, email(?<hint> \(give laravel\.Users a provider with its own UpdateRememberToken\) \(auth\.Logout at example\.com/app/auth/session/unkeyed/unkeyed\.go:42\))$`
	laravel.Run(laravel.Options{Middleware: unkeyed.Middleware, Routes: laravel.Routes{Web: unkeyed.Routes}})
}
