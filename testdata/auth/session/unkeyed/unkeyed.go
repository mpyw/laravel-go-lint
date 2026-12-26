// Package unkeyed holds a program whose user model has no id column, and that logs users
// out. unkeyedapp is its command, which has the report.
package unkeyed

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Member has its key in a column of another name.
type Member struct {
	ID    int64 `db:"member_id"`
	Email string
}

func (Member) AuthIdentifier() string    { return "1" }
func (Member) AuthPassword() string      { return "" }
func (Member) AuthRememberToken() string { return "" }

// Middleware logs members in.
func Middleware(m *laravel.Middleware, _ *config.Config) {
	m.Web.Append(auth.Session[Member]{})
}

// Routes logs users out. The oracle requests each route that Cases and Clean name.
func Routes(route *routing.Router, _ *config.Config) {
	route.Get("/logout", logout)
	route.Get("/leave", leave)
}

// Cases are the routes that panic.
var Cases = []string{"/logout"}

// Clean are those that auth.ModelUsers can serve.
var Clean = []string{"/leave"}

func logout(r *web.Request) *web.Response {
	_ = auth.Login(r, &Member{ID: 1}, false)
	_ = auth.Logout(r)

	return web.Text("")
}

func leave(r *web.Request) *web.Response {
	_ = auth.Login(r, &Member{ID: 1}, false)
	_ = auth.LogoutCurrentDevice(r)

	return web.Text("")
}
