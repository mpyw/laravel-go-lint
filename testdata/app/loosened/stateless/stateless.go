// Package stateless has the middleware of an application that writes out that its API routes
// don't use the session.
package stateless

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

// Off sets StatefulAPI to what it is.
var Off = laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
	m.StatefulAPI = false
	m.Web.Append(auth.Session[User]{}, middleware.ValidateCSRFToken{Except: []string{"hooks/*"}})
}}
