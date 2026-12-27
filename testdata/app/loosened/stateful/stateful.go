// Package stateful has the middleware of applications whose API routes use the session. The
// framework gives those the last EncryptCookies and ValidateCSRFToken of the web stack.
package stateful

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
)

// A User can be logged in.
type User struct{ ID int64 }

func (User) AuthIdentifier() string    { return "1" }
func (User) AuthPassword() string      { return "" }
func (User) AuthRememberToken() string { return "" }

var hooks = []string{"api/hooks/*"}

// Appended loosens API routes alone, so a report that says it has no effect would be wrong.
var Appended = laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
	m.StatefulAPI = true
	m.Web.Append(auth.Session[User]{}, middleware.ValidateCSRFToken{Except: hooks})
}}

// Both has an appended one too.
var Both = laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
	m.Web.Prepend(middleware.EncryptCookies{Except: []string{"theme"}})
	m.Web.Append(middleware.EncryptCookies{Except: []string{"theme"}})
}}

// Prepended has the default one after it.
var Prepended = laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
	m.StatefulAPI = true
	m.Web.Append(auth.Session[User]{})
	m.Web.Prepend(middleware.ValidateCSRFToken{Except: hooks})
}}

// Trimmed adds one of those that run on every request.
var Trimmed = laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
	m.Web.Append(middleware.TrimStrings{Except: []string{"bio"}})
}}
