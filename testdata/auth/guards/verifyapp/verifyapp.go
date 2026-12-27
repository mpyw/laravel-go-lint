// Command verifyapp is the program of package verify.
package main

import (
	"go.laravel.com"
	"go.laravel.com/config"

	"example.com/app/auth/guards/verify"
)

func main() {
	laravel.Run(laravel.Options{
		Middleware: func(*laravel.Middleware, *config.Config) {},
		Users: []laravel.UserProvider{
			laravel.Users[verify.Lacking](verify.Lacks{}),       // want `VerifyEmail stores the verification with the application's Users, but verify\.Lacks has no MarkEmailAsVerified method: add one, or embed auth\.ModelUsers`
			laravel.Users[verify.Misshaped](verify.Misshapes{}), // want `VerifyEmail stores the verification with the application's Users, but verify\.Misshapes has no MarkEmailAsVerified method: add one, or embed auth\.ModelUsers`
			laravel.Users[verify.Pointed](verify.Points{}),      // want `VerifyEmail stores the verification with the application's Users, but verify\.Points has no MarkEmailAsVerified method: add one, or embed auth\.ModelUsers`
			laravel.Users[verify.Stored](verify.Stores{}),
			laravel.Users[verify.Unasked](verify.Unasks{}),
			laravel.Users(verify.Users),
		},
		Routes: laravel.Routes{Web: verify.Routes},
	})
}
