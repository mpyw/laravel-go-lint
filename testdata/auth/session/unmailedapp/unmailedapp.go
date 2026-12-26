// Command unmailedapp is the program of package unmailed.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/session/unmailed"
)

func main() { // want `^Member has no column "email": its columns are id, handle(?<hint> \(set auth\.Session's Username to the column of the login\) \(auth\.Session at example\.com/app/auth/session/unmailed/unmailed\.go:30\))$` `^Member has no column "email": its columns are id, handle(?<hint> \(give laravel\.Users a provider with its own FindForLogin\) \(auth\.Validate at example\.com/app/auth/session/unmailed/unmailed\.go:41\))$` `^Member has no column "email": its columns are id, handle(?<hint> \(give laravel\.Users a provider with its own FindByEmail\) \(auth\.SendResetLinkWith at example\.com/app/auth/session/unmailed/unmailed\.go:42\))$` `^Member has no column "email": its columns are id, handle(?<hint> \(give laravel\.Users a provider with its own FindByEmail\) \(auth\.SendResetLink at example\.com/app/auth/session/unmailed/unmailed\.go:43\))$` `^Member has no column "email": its columns are id, handle(?<hint> \(give laravel\.Users a provider with its own FindByEmail\) \(auth\.ValidateResetToken at example\.com/app/auth/session/unmailed/unmailed\.go:44\))$` `^Member has no column "email": its columns are id, handle(?<hint> \(give laravel\.Users a provider with its own FindByEmail\) \(auth\.ResetPassword at example\.com/app/auth/session/unmailed/unmailed\.go:45\))$`
	_ = laravel.Options{Middleware: unmailed.Middleware}
	_ = unmailed.Cases
}
