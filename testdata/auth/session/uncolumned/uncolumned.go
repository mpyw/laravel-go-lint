// Package uncolumned holds a program that sets up two-factor authentication, whose user model has no field for the column. uncolumnedapp and wrappedupdateapp are its commands, which have the reports.
package uncolumned

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Member keeps its credentials in a column of another name.
type Member struct {
	ID       int64
	Password string
	Secret   *crypt.Encrypted[auth.TwoFactorCredentials] `json:"-"`
}

func (Member) AuthIdentifier() string    { return "1" }
func (Member) AuthPassword() string      { return "" }
func (Member) AuthRememberToken() string { return "" }

// TwoFactorCredentials are those of the field.
func (m Member) TwoFactorCredentials() *auth.TwoFactorCredentials {
	if m.Secret == nil {
		return nil
	}

	return &m.Secret.Value
}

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

// Wrapped has the UpdateTwoFactor of auth.ModelUsers.
type Wrapped struct{ auth.ModelUsers[Member] }

// Own stores the credentials in a way of its own.
type Own struct{ auth.ModelUsers[Member] }

// UpdateTwoFactor stores nothing.
func (Own) UpdateTwoFactor(_ context.Context, m *Member, _ auth.TwoFactorUpdate) (*Member, error) {
	return m, nil
}
