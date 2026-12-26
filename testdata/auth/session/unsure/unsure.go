// Command unsure is an application that registers its providers in a generic function, so
// that which user types have one isn't known.
package main

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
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

type box[T any] struct{ Item T }

func (box[T]) AuthIdentifier() string    { return "" }
func (box[T]) AuthPassword() string      { return "" }
func (box[T]) AuthRememberToken() string { return "" }

// guard gives guards of a type that isn't known.
func guard[U auth.Authenticatable, T any]() []web.Middleware {
	return []web.Middleware{auth.Session[U]{}, auth.Session[box[T]]{}, auth.Session[*box[T]]{}}
}

// Pointer guards log in no model.
var pointers = []web.Middleware{auth.Session[*Member]{}}

func options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{Web: routes},
		Users:  []laravel.UserProvider{provide[Member](auth.ModelUsers[Member]{Username: "handle"})},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(auth.Session[Member]{})
		},
	}
}

func routes(route *routing.Router, _ *config.Config) { route.Get("/", handle) }

func handle(r *web.Request) *web.Response {
	_ = auth.Attempt(r, "a", "secret", false)
	_ = auth.Logout(r)
	keep(auth.Validate[Member](r, "a", "secret"))
	keep(auth.ResetPassword[Member](r, "a", "token", "secret"))

	return web.Text("")
}

// keep reads what a lookup gives.
func keep[T any](T, error) {}

func main() {
	_, _ = pointers, guard[Member, int]
	laravel.Run(options())
}
