// Package promoted sets the Username of the ModelUsers as a field that is promoted.
package promoted

import (
	"go.laravel.com"
	"go.laravel.com/auth"

	"example.com/app/auth/username"
)

type Users struct {
	auth.ModelUsers[username.Member]
	Note string
}

var (
	_ = laravel.Users[username.Member](Users{Username: "handle", Note: "x"})
	_ = auth.Session[username.Member]{Username: "handle"}
)
