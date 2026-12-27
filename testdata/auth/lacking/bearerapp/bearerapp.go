// Command bearerapp runs the application of package bearer.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/lacking/bearer"
)

func main() { // want `RequirePassword needs a session: use it on routes with StartSession and auth\.Session(?<hint> \(only the routes of Routes\.Web have auth\.Session: register it there\) \(auth\.RequirePassword at example\.com/app/auth/lacking/bearer/bearer\.go:39\))$` `personal access tokens belong to people\.User, not people\.Admin(?<hint> \(auth\.CreateToken at example\.com/app/auth/lacking/calls/calls\.go:39\))$` `personal access tokens belong to people\.User, not people\.Admin(?<hint> \(auth\.Tokens at example\.com/app/auth/lacking/calls/calls\.go:49\))$` `personal access tokens belong to people\.User, not people\.Admin(?<hint> \(auth\.FindToken at example\.com/app/auth/lacking/calls/calls\.go:56\))$` `personal access tokens belong to people\.User, not people\.Admin(?<hint> \(auth\.RevokeAllTokens at example\.com/app/auth/lacking/calls/calls\.go:63\))$` `Attempt needs a session, but this request uses a request guard or auth\.WithUser instead of auth\.Session(?<hint> \(only the routes of Routes\.Web have auth\.Session: register it there\) \(auth\.AttemptThrottled at example\.com/app/auth/lacking/calls/calls\.go:75\))$` `Login needs a session, but this request uses a request guard or auth\.WithUser instead of auth\.Session(?<hint> \(only the routes of Routes\.Web have auth\.Session: register it there\) \(auth\.LoginWithTwoFactor at example\.com/app/auth/lacking/calls/calls\.go:85\))$` `Logout needs a session, but this request uses a request guard or auth\.WithUser instead of auth\.Session(?<hint> \(only the routes of Routes\.Web have auth\.Session: register it there\) \(auth\.Logout at example\.com/app/auth/lacking/calls/calls\.go:89\))$`
	laravel.Run(bearer.Options())
}
