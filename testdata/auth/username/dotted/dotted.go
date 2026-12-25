// Package dotted imports the framework's root package with a dot.
package dotted

import (
	. "go.laravel.com"
	"go.laravel.com/auth"

	"example.com/app/auth/username"
)

var (
	_ = Users[username.Member](auth.ModelUsers[username.Member]{})
	_ = auth.Session[username.Member]{Username: "handle"} // want `is looked up by email, not handle`
)
