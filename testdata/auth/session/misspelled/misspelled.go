// Package misspelled holds a program whose auth.Session names a column that its user model
// lacks, and that logs users in. misspelledapp is its command, which has the reports.
package misspelled

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/web"
)

// Member logs in by its handle.
type Member struct {
	ID     int64
	Handle string
}

func (Member) AuthIdentifier() string    { return "1" }
func (Member) AuthPassword() string      { return "" }
func (Member) AuthRememberToken() string { return "" }

// Middleware logs members in by a column that they don't have.
func Middleware(m *laravel.Middleware, _ *config.Config) {
	m.Web.Append(auth.Session[Member]{Username: "handel"})
}

// Cases are the logins, which each run in a request.
var Cases = []func(r *web.Request){
	func(r *web.Request) { _ = auth.Attempt(r, "a", "secret", false) },
}
