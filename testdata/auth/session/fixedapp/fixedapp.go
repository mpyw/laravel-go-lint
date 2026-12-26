// Command fixedapp is the program of package named with the provider that the reports on
// namedapp ask for.
package main

import (
	"go.laravel.com"
	"go.laravel.com/auth"

	"example.com/app/auth/session/named"
)

func main() {
	laravel.Run(laravel.Options{
		Users: []laravel.UserProvider{
			laravel.Users[named.Member](named.Members{ModelUsers: auth.ModelUsers[named.Member]{Username: "handle"}}),
		},
		Middleware: named.Middleware,
		Routes:     laravel.Routes{Web: named.Routes},
	})
}
