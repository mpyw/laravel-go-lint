// Command ownupdateapp is the program of package uncolumned with a provider that stores the credentials itself.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/session/uncolumned"
)

func main() {
	laravel.Run(laravel.Options{Middleware: uncolumned.Middleware, Routes: laravel.Routes{Web: uncolumned.Routes}, Users: []laravel.UserProvider{laravel.Users[uncolumned.Member](uncolumned.Own{})}})
}
