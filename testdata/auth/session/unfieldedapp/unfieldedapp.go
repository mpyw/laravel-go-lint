// Command unfieldedapp is the program of package unfielded.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/session/unfielded"
)

func main() { // want `unfielded\.Member needs a two_factor column(?<hint> \(declare a field TwoFactor \*crypt\.Encrypted\[auth\.TwoFactorCredentials\] with the tag json:"-"\) \(auth\.ConfirmTwoFactor at example\.com/app/auth/session/unfielded/unfielded\.go:40\))$`
	laravel.Run(laravel.Options{Middleware: unfielded.Middleware, Routes: laravel.Routes{Web: unfielded.Routes}})
}
