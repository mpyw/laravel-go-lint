// Command mistaken is an application as laravel new lays one out, with one mistake of each check of
// what a program sets up for auth. The options are in package bootstrap.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/skeleton/mistaken/bootstrap"
)

func main() { // want `User has no column "handel": its columns are user_id, handle, password, remember_token(?<hint> \(did you mean "handle"\?\) \(auth\.Session at example\.com/app/auth/skeleton/mistaken/bootstrap/app\.go:52\))$` `User has no column "email": its columns are user_id, handle, password, remember_token(?<hint> \(auth\.ResetPassword at example\.com/app/auth/skeleton/mistaken/handlers/passwords/passwords\.go:36\))$` `User has no column "id": its columns are user_id, handle, password, remember_token(?<hint> \(auth\.Logout at example\.com/app/auth/skeleton/mistaken/handlers/sessions/sessions\.go:40\))$` `VerifyEmail stores the verification with the application's Users, but models\.Clients has no MarkEmailAsVerified method: add one, or embed auth\.ModelUsers(?<hint> \(laravel\.Users at example\.com/app/auth/skeleton/mistaken/bootstrap/app\.go:50\))$` `social\.Redirect at example\.com/app/auth/skeleton/mistaken/handlers/socials/socials\.go:10 answers 404 for the provider "GitLab", since nothing registers it: give social\.Redirect "gitlab"`
	laravel.Run(bootstrap.Options())
}
