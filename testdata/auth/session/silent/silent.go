// Command silent is an application with several user types, which auth.ModelUsers looks up
// only where it can, or where it isn't certain to.
package main

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/web"
)

// Member logs in by its handle, and has no email column.
type Member struct {
	ID     int64
	Handle string
}

func (Member) AuthIdentifier() string    { return "1" }
func (Member) AuthPassword() string      { return "" }
func (Member) AuthRememberToken() string { return "" }

// Admin is another user type, with a key in another column.
type Admin struct {
	ID    int64 `db:"admin_id"`
	Email string
}

func (Admin) AuthIdentifier() string    { return "1" }
func (Admin) AuthPassword() string      { return "" }
func (Admin) AuthRememberToken() string { return "" }

// Guest has a provider of its own.
type Guest struct{ ID int64 }

func (Guest) AuthIdentifier() string    { return "1" }
func (Guest) AuthPassword() string      { return "" }
func (Guest) AuthRememberToken() string { return "" }

// Token is no model, and has no provider.
type Token struct{ Name string }

func (Token) AuthIdentifier() string    { return "1" }
func (Token) AuthPassword() string      { return "" }
func (Token) AuthRememberToken() string { return "" }

// Visitor is Guest under another name, which has the provider of Guest.
type Visitor = Guest

type guests struct{}

func (guests) Find(context.Context, string) (*Guest, error)         { return nil, nil }
func (guests) FindForLogin(context.Context, string) (*Guest, error) { return nil, nil }
func (guests) FindByEmail(context.Context, string) (*Guest, error)  { return nil, nil }
func (guests) UpdatePassword(context.Context, *Guest, string) error { return nil }
func (guests) UpdateRememberToken(context.Context, *Guest, string) error {
	return nil
}

var options = laravel.Options{
	Users: []laravel.UserProvider{laravel.Users[Guest](guests{})},
	Middleware: func(m *laravel.Middleware, _ *config.Config) {
		// Two types of session: what auth.Attempt and auth.Logout reach isn't certain.
		m.Web.Append(auth.Session[Member]{Username: "login"})
		m.API.Append(auth.Session[Admin]{})
		m.Global.Append(auth.Session[Guest]{Username: "login"})
	},
}

func handle(r *web.Request) {
	_ = auth.Attempt(r, "a", "secret", false)
	_ = auth.Logout(r)
	keep(auth.Validate[Admin](r, "a", "secret"))
	keep(auth.Validate[Guest](r, "a", "secret"))
	keep(auth.Validate[Member](r, "a", "secret"))
	keep(auth.ResetPassword[Guest](r, "a", "token", "secret"))
	keep(auth.ResetPassword[Visitor](r, "a", "token", "secret"))
	keep(auth.Validate[Visitor](r, "a", "secret"))
	keep(auth.ResetPassword[Admin](r, "a", "token", "secret"))
	keep(auth.ResetPassword[Token](r, "a", "token", "secret"))
}

// keep reads what a lookup gives.
func keep[T any](T, error) {}

func main() { _, _ = options, handle }
