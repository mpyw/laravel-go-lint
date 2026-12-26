// Package single holds the cases of two auth.Session in the web stack of an application whose
// API routes read a token or the session, so that it doesn't start. singleapp is the command
// of Tokens.
package single

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"

	"example.com/app/auth/guards/people"
)

type (
	users  = auth.Session[people.User]
	admins = auth.Session[people.Admin]
)

// Middleware are the options that laravel.New refuses.
var Middleware = []laravel.Options{
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Tokens = true
		m.TokenPrefix = "app_"
		m.Web.Append(users{}, admins{}) // want `^API authentication needs a single auth\.Session in the web middleware group(?<hint> \(keep one of them\))$`
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(users{}, admins{}) // want `^API authentication needs a single auth\.Session in the web middleware group(?<hint> \(keep one of them\))$`
		(m.StatefulAPI) = true
	}},
}

// Tokens is the middleware of singleapp.
func Tokens(m *laravel.Middleware, _ *config.Config) {
	m.Tokens = true
	m.Web.Append(users{}, admins{})
}
