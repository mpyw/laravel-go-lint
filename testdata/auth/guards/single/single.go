// Package single holds the cases of two auth.Session in the web stack of an application whose
// API routes read a token or the session, so that it doesn't start. singleapp is the command
// of Tokens.
package single

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"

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
		m.Web.Append(users{}, admins{}) // want `API authentication needs a single auth\.Session in the web middleware group(?<hint> \(keep one of them\))$`
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(users{}, admins{}) // want `API authentication needs a single auth\.Session in the web middleware group(?<hint> \(keep one of them\))$`
		(m.StatefulAPI) = true
	}},
	// The two may have one user type, or a middleware between them.
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Tokens = true
		m.Web.Append(users{})
		m.Web.Append(users{Username: "email"}) // want `API authentication needs a single auth\.Session in the web middleware group(?<hint> \(keep one of them\))$`
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Tokens = true
		m.Web.Append(admins{}, middleware.TrimStrings{}, users{}) // want `API authentication needs a single auth\.Session in the web middleware group(?<hint> \(keep one of them\))$`
	}},
}

// Clean are the options with one guard in the web stack, or without a guard for API routes.
var Clean = []laravel.Options{
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Tokens = true
		m.Web.Append(users{})
		m.API.Append(users{})
	}},
	{Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(users{})
		m.Web.Append(users{Username: "email"})
	}},
	{Middleware: func(m *laravel.Middleware, cfg *config.Config) {
		m.Tokens = true
		if cfg.App.Debug {
			m.Web.Append(users{Username: "email"})
		} else {
			m.Web.Append(users{})
		}
	}},
}

// Tokens is the middleware of singleapp.
func Tokens(m *laravel.Middleware, _ *config.Config) {
	m.Tokens = true
	m.Web.Append(users{}, admins{})
}
