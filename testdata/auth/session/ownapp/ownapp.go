// Command ownapp is a program of one package, so its reports are at the guard and the call.
package main

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Member has neither an email nor an id column.
type Member struct {
	ID     int64 `db:"member_id"`
	Handle string
}

func (Member) AuthIdentifier() string    { return "1" }
func (Member) AuthPassword() string      { return "" }
func (Member) AuthRememberToken() string { return "" }

func routes(route *routing.Router, _ *config.Config) {
	route.Get("/attempt", func(r *web.Request) *web.Response {
		if err := auth.Attempt(r, "a", "secret", false); err != nil {
			return web.Fail(err)
		}

		return web.Text("")
	})
	route.Get("/logout", func(r *web.Request) *web.Response {
		if err := auth.Logout(r); err != nil { // want `Member has no column "id": its columns are member_id, handle`
			return web.Fail(err)
		}

		return web.Text("")
	})
}

// member finds the member of a token.
func member(*web.Request) (*Member, error) { return nil, nil }

func tokens(route *routing.Router, _ *config.Config) {
	// The guard of an API route isn't one of a web route.
	route.Middleware(auth.Via(member)).Get("/me", func(*web.Request) *web.Response { return web.Text("") })
}

func main() {
	laravel.Run(laravel.Options{
		Routes: laravel.Routes{Web: routes, API: tokens},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(&auth.Session[Member]{}) // want `Member has no column "email": its columns are member_id, handle(?<hint> \(set auth\.Session's Username to the column of the login\))$`
		},
	})
}
