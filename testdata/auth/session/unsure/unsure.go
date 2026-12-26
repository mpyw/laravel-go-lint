// Command unsure is an application that registers its providers in a generic function, so
// that which user types have one isn't known.
package main

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/web"
)

// Member has no email column.
type Member struct {
	ID     int64 `db:"member_id"`
	Handle string
}

func (Member) AuthIdentifier() string    { return "1" }
func (Member) AuthPassword() string      { return "" }
func (Member) AuthRememberToken() string { return "" }

func provide[U auth.Authenticatable](users auth.Users[U]) laravel.UserProvider {
	return laravel.Users[U](users)
}

var options = laravel.Options{
	Users: []laravel.UserProvider{provide[Member](auth.ModelUsers[Member]{Username: "handle"})},
	Middleware: func(m *laravel.Middleware, _ *config.Config) {
		m.Web.Append(auth.Session[Member]{})
	},
}

func handle(r *web.Request) {
	_ = auth.Attempt(r, "a", "secret", false)
	_ = auth.Logout(r)
	keep(auth.Validate[Member](r, "a", "secret"))
	keep(auth.ResetPassword[Member](r, "a", "token", "secret"))
}

// keep reads what a lookup gives.
func keep[T any](T, error) {}

func main() { _, _ = options, handle }
