package stacks_test

import (
	"go.laravel.com"

	"go.laravel.com/auth"

	"example.com/app/auth/guards/people"
)

// Both is a guard of a test, which nothing reports.
func Both(m *laravel.Middleware) {
	m.Web.Append(auth.Session[people.User]{}, auth.Session[people.Admin]{})
}
