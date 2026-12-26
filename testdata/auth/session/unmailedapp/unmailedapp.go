// Command unmailedapp is the program of package unmailed.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/session/unmailed"
)

func main() { // want `Member has no column "email": its columns are id, handle(?<hint> \(set auth\.Session's Username to the column of the login\) \(auth\.Session at example\.com/app/auth/session/unmailed/unmailed\.go:31\))$` `Member has no column "email": its columns are id, handle(?<hint> \(give laravel\.Users a provider with its own FindForLogin\) \(auth\.Validate at example\.com/app/auth/session/unmailed/unmailed\.go:68\))$` `Member has no column "email": its columns are id, handle(?<hint> \(auth\.SendResetLinkWith at example\.com/app/auth/session/unmailed/unmailed\.go:49\))$` `Member has no column "email": its columns are id, handle(?<hint> \(auth\.SendResetLink at example\.com/app/auth/session/unmailed/unmailed\.go:78\))$` `Member has no column "email": its columns are id, handle(?<hint> \(auth\.ValidateResetToken at example\.com/app/auth/session/unmailed/unmailed\.go:84\))$` `Member has no column "email": its columns are id, handle(?<hint> \(auth\.ResetPassword at example\.com/app/auth/session/unmailed/unmailed\.go:90\))$`
	laravel.Run(options())
}

func options() laravel.Options {
	return laravel.Options{Middleware: unmailed.Middleware, Routes: laravel.Routes{Web: unmailed.Routes}}
}
