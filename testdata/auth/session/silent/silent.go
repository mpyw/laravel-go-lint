// Command silent is an application with several user types, which auth.ModelUsers looks up
// only where it can, or where it isn't certain to.
package main

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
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

func options() laravel.Options {
	return laravel.Options{
		Users:  []laravel.UserProvider{laravel.Users[Guest](guests{})},
		Routes: laravel.Routes{Web: routes},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			// Two types of session: what auth.Attempt and auth.Logout reach isn't certain.
			m.Web.Append(auth.Session[Member]{Username: "login"})
			m.API.Append(auth.Session[Admin]{})
			m.Global.Append(auth.Session[Guest]{Username: "login"})
		},
	}
}

func routes(route *routing.Router, _ *config.Config) { route.Get("/", handle) }

var name = "login"

// Membership is the join row of a Joined.
type Membership struct{ Role string }

// Joined is a user with its join row, which a query can't read.
type Joined struct {
	ID   int64
	Join Membership `model:"join"`
}

func (Joined) AuthIdentifier() string    { return "1" }
func (Joined) AuthPassword() string      { return "" }
func (Joined) AuthRememberToken() string { return "" }

// Guards that aren't read, or are given in other forms.
func guards(m *laravel.Middleware) {
	m.Web.Append(auth.Session[Admin]{"login", 0})
	m.Web.Append(&auth.Session[Admin]{Username: name})
	m.Web.Append(auth.Session[Joined]{Username: "login"})
	m.Web = web.Stack{0: (auth.Session[Admin]{Username: "login"})}
}

var handlers = []any{auth.Session[Admin].Handle}

// Providers that aren't registered.
var made = laravel.Users[Guest]

func use(func(auth.Users[Guest]) laravel.UserProvider) {}

var nothing = laravel.Users[Token](nil)

func providers() { use(laravel.Users[Guest]) }

func handle(r *web.Request) *web.Response {
	_ = auth.Attempt(r, "a", "secret", false)
	_ = auth.Logout(r)
	_ = auth.ConfirmTwoFactor(r, "123456")
	keep(auth.Validate[Admin](r, "a", "secret"))
	keep(auth.Validate[Guest](r, "a", "secret"))
	keep(auth.Validate[Member](r, "a", "secret"))
	keep(auth.ResetPassword[Guest](r, "a", "token", "secret"))
	keep(auth.ResetPassword[Visitor](r, "a", "token", "secret"))
	keep(auth.Validate[Visitor](r, "a", "secret"))
	keep(auth.ResetPassword[Admin](r, "a", "token", "secret"))
	keep(auth.ResetPassword[Token](r, "a", "token", "secret"))

	return web.Text("")
}

// keep reads what a lookup gives.
func keep[T any](T, error) {}

func main() {
	_, _, _, _, _ = guards, handlers, made, nothing, providers
	laravel.Run(options())
}

// named only names a guard, and makes none.
var named *auth.Session[Admin]

var _ = named
