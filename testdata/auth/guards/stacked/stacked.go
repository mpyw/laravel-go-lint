// Package stacked has the middleware of an application, whose options are in stacksapp.
package stacked

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"

	"example.com/app/auth/guards/people"
)

// Middleware gives the web stack two guards.
func Middleware(m *laravel.Middleware, _ *config.Config) {
	m.Web.Append(auth.Session[people.User]{}, auth.Session[people.Admin]{})
}
