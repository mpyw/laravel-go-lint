// Command providedapp is the program of package provided.
package main

import (
	"go.laravel.com"
	"go.laravel.com/auth"

	"example.com/app/auth/session/provided"
)

func main() { // want `Member has no column "email": its columns are member_id, handle(?<hint> \(give laravel\.Users a provider with its own FindByEmail\) \(auth\.ResetPassword at example\.com/app/auth/session/provided/provided\.go:38\))$`
	_ = laravel.Options{
		Users: []laravel.UserProvider{
			laravel.Users[provided.Member](provided.Accounts{auth.ModelUsers[provided.Member]{Username: "handle"}}),
		},
		Middleware: provided.Middleware,
	}
	_, _ = provided.Cases, provided.Clean
}
