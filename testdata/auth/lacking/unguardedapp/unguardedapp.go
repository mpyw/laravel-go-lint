// Command unguardedapp runs the application of package unguarded.
package main

import (
	"go.laravel.com"

	"example.com/app/auth/lacking/unguarded"
)

func main() { // want `enable personal access tokens by setting m\.Tokens = true in bootstrap/app\.go(?<hint> \(auth\.CreateToken at example\.com/app/auth/lacking/calls/calls\.go:22\))$` `ctx has no authentication: on a route, append auth\.Session to the web middleware group, after StartSession, enable personal access tokens with m\.Tokens = true, or protect the route with auth\.Via; a queued job, a command, and a scheduled task have no logged-in user, so pass one with auth\.WithUser\(ctx, &user\)(?<hint> \(only the routes of Routes\.Web have auth\.Session: register it there\) \(auth\.Attempt at example\.com/app/auth/lacking/calls/calls\.go:70\))$` `ctx has no authentication for people\.User: on a route, append auth\.Session\[people\.User\]\{\} to the web middleware group, after StartSession, enable personal access tokens with m\.Tokens = true, or protect the route with auth\.Via; a queued job, a command, and a scheduled task have no logged-in user, so pass one with auth\.WithUser\(ctx, &user\)(?<hint> \(only the routes of Routes\.Web have auth\.Session: register it there\) \(auth\.Login at example\.com/app/auth/lacking/calls/calls\.go:80\))$` `ctx has no authentication: on a route, append auth\.Session to the web middleware group, after StartSession, enable personal access tokens with m\.Tokens = true, or protect the route with auth\.Via; a queued job, a command, and a scheduled task have no logged-in user, so pass one with auth\.WithUser\(ctx, &user\)(?<hint> \(only the routes of Routes\.Web have auth\.Session: register it there\) \(auth\.ConfirmPassword at example\.com/app/auth/lacking/calls/calls\.go:92\))$` `ctx has no authentication: on a route, append auth\.Session to the web middleware group, after StartSession, enable personal access tokens with m\.Tokens = true, or protect the route with auth\.Via; a queued job, a command, and a scheduled task have no logged-in user, so pass one with auth\.WithUser\(ctx, &user\)(?<hint> \(only the routes of Routes\.Web have auth\.Session: register it there\) \(auth\.RequirePassword at example\.com/app/auth/lacking/unguarded/unguarded\.go:35\))$`
	laravel.Run(unguarded.Options())
}
