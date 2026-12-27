// Package unfielded holds a program that sets up two-factor authentication, whose user model keeps no credentials. unfieldedapp is its command, which has the report.
package unfielded

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Member has nothing that keeps its credentials.
type Member struct {
	ID       int64
	Password string
}

func (Member) AuthIdentifier() string    { return "1" }
func (Member) AuthPassword() string      { return "" }
func (Member) AuthRememberToken() string { return "" }

// TwoFactorCredentials are none.
func (Member) TwoFactorCredentials() *auth.TwoFactorCredentials { return nil }

// TwoFactorAccount is a name.
func (Member) TwoFactorAccount() string { return "ada" }

// Middleware logs members in.
func Middleware(m *laravel.Middleware, _ *config.Config) { m.Web.Append(auth.Session[Member]{}) }

// Routes confirms the setup.
func Routes(route *routing.Router, _ *config.Config) {
	route.Get("/challenge", page).Name("two-factor.challenge")
	route.Post("/confirm", confirm)
}

func page(*web.Request) *web.Response { return web.Text("") }

func confirm(r *web.Request) *web.Response {
	if err := auth.ConfirmTwoFactor(r, r.FormValue("code")); err != nil {
		return web.Fail(err)
	}

	return web.Text("confirmed")
}
