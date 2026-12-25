// Package twice holds two applications, so a session may not be of the one that has the
// provider.
package twice

import (
	"go.laravel.com"
	"go.laravel.com/auth"

	"example.com/app/auth/username"
)

var (
	Web     = laravel.Options{Users: []laravel.UserProvider{laravel.Users[username.Member](auth.ModelUsers[username.Member]{})}}
	Admin   = laravel.Options{}
	Session = auth.Session[username.Member]{Username: "handle"}
)
