// Package misspelled holds a program whose auth.Session names a column that its user model
// lacks, and that logs users in. misspelledapp is its command, which has the reports.
package misspelled

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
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
	m.Tokens, m.StatefulAPI = true, true
	m.TokenPrefix = "app_"
	m.TrustedHeaders = []string{"X-Forwarded-For"}
	m.Web.Append(auth.Session[Member]{Username: "handel"})
}

// Routes logs members in. The oracle requests each route that Cases names.
func Routes(route *routing.Router, _ *config.Config) {
	route.Get("/attempt", attempt)
}

// Cases are the routes that panic.
var Cases = []string{"/attempt"}

func attempt(r *web.Request) *web.Response {
	_ = auth.Attempt(r, "a", "secret", false)

	return web.Text("")
}
