// Package provided holds a program whose provider finds users as auth.ModelUsers does, but
// for what it declares. providedapp is its command, which has the report.
package provided

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Member has no email column, and its key is in another column than id.
type Member struct {
	ID     int64 `db:"member_id"`
	Handle string
}

func (Member) AuthIdentifier() string    { return "1" }
func (Member) AuthPassword() string      { return "" }
func (Member) AuthRememberToken() string { return "" }

// Accounts keeps the remember token itself, and looks up an address as auth.ModelUsers does.
type Accounts struct{ auth.ModelUsers[Member] }

// UpdateRememberToken keeps nothing.
func (Accounts) UpdateRememberToken(context.Context, *Member, string) error { return nil }

// Middleware logs members in.
func Middleware(m *laravel.Middleware, _ *config.Config) {
	m.Web.Append(auth.Session[Member]{})
}

// Routes looks users up. The oracle requests each route that Cases and Clean name.
func Routes(route *routing.Router, _ *config.Config) {
	route.Get("/reset", reset)
	route.Get("/attempt", attempt)
	route.Get("/logout", logout)
}

// Cases are the routes that panic.
var Cases = []string{"/reset"}

// Clean are those that the provider can serve.
var Clean = []string{"/attempt", "/logout"}

func reset(r *web.Request) *web.Response {
	_, _ = auth.ResetPassword[Member](r, "ada", "token", "secret")

	return web.Text("")
}

func attempt(r *web.Request) *web.Response {
	_ = auth.Attempt(r, "ada", "secret", false)

	return web.Text("")
}

func logout(r *web.Request) *web.Response {
	_ = auth.Login(r, &Member{ID: 1}, false)
	_ = auth.Logout(r)

	return web.Text("")
}
