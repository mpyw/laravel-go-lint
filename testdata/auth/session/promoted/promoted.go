// Package promoted holds a program that sets up two-factor authentication, whose user model has the column in a struct that it embeds. promotedapp is its command, which has the report.
package promoted

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Secrets has the column.
type Secrets struct {
	TwoFactor *crypt.Encrypted[auth.TwoFactorCredentials] `json:"-"`
}

// Member embeds it.
type Member struct {
	ID       int64
	Password string
	Secrets  `db:",embed"`
}

func (Member) AuthIdentifier() string    { return "1" }
func (Member) AuthPassword() string      { return "" }
func (Member) AuthRememberToken() string { return "" }

// TwoFactorCredentials are those of the field.
func (m Member) TwoFactorCredentials() *auth.TwoFactorCredentials {
	if m.TwoFactor == nil {
		return nil
	}

	return &m.TwoFactor.Value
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
