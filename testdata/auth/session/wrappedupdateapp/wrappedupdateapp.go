// Command wrappedupdateapp is the program of package uncolumned with a provider that embeds auth.ModelUsers.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/session/uncolumned"
)

func main() { // want `uncolumned\.Member needs a two_factor column(?<hint> \(give its field Secret the tag db:"two_factor"\) \(auth\.ConfirmTwoFactor at example\.com/app/auth/session/uncolumned/uncolumned\.go:50\))$`
	laravel.Run(laravel.Options{Middleware: uncolumned.Middleware, Routes: laravel.Routes{Web: uncolumned.Routes}, Users: []laravel.UserProvider{laravel.Users[uncolumned.Member](uncolumned.Wrapped{})}})
}
