// Command promotedapp is the program of package promoted.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/session/promoted"
)

func main() { // want `promoted\.Member needs a two_factor column(?<hint> \(move the field out of the embedded struct: auth doesn't look into one\) \(auth\.ConfirmTwoFactor at example\.com/app/auth/session/promoted/promoted\.go:53\))$`
	laravel.Run(laravel.Options{Middleware: promoted.Middleware, Routes: laravel.Routes{Web: promoted.Routes}})
}
