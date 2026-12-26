// Command providedapp is the program of package provided.
package main

import (
	"go.laravel.com"
	"go.laravel.com/auth"

	"example.com/app/auth/session/provided"
)

func main() { // want `Member has no column "email": its columns are member_id, handle(?<hint> \(embed the provider that laravel\.Users is given in a type with its own FindByEmail\) \(auth\.ResetPassword at example\.com/app/auth/session/provided/provided\.go:50\))$`
	laravel.Run(laravel.Options{
		Users: []laravel.UserProvider{
			laravel.Users[provided.Member](provided.Accounts{auth.ModelUsers[provided.Member]{Username: "handle"}}),
		},
		Middleware: provided.Middleware,
		Routes:     laravel.Routes{Web: provided.Routes},
	})
}
