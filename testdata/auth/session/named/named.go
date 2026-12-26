// Package named holds a program whose auth.Session names the column of its logins, and whose
// users auth.ModelUsers can't reset or log out. namedapp is its command, which has the
// reports, and fixedapp is it with the provider that they ask for.
package named

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Member logs in by its handle, and has neither an email nor an id column.
type Member struct {
	ID            int64 `db:"member_id"`
	Handle        string
	Password      string
	RememberToken string
}

// AuthIdentifier is the handle.
func (m Member) AuthIdentifier() string { return m.Handle }

// AuthPassword is the hash.
func (m Member) AuthPassword() string { return m.Password }

// AuthRememberToken is the token.
func (m Member) AuthRememberToken() string { return m.RememberToken }

// Members finds a member by its handle, and keeps no token.
type Members struct{ auth.ModelUsers[Member] }

// Find looks a member up by its handle.
func (Members) Find(ctx context.Context, id string) (*Member, error) {
	member, err := model.Query[Member]().Where("handle", "=", id).First(ctx)

	return auth.Found(&member, err)
}

// FindByEmail finds the member of an address.
func (m Members) FindByEmail(ctx context.Context, email string) (*Member, error) {
	return m.Find(ctx, email)
}

// UpdateRememberToken keeps nothing.
func (Members) UpdateRememberToken(context.Context, *Member, string) error { return nil }

// Middleware logs members in by their handle.
func Middleware(m *laravel.Middleware, _ *config.Config) {
	m.Web.Append(auth.Session[Member]{Username: "handle"})
}

// Routes logs members in and out. The oracle requests each route.
func Routes(route *routing.Router, _ *config.Config) {
	route.Get("/attempt", attempt)
	route.Get("/logout", logout)
	route.Get("/reset", reset)
}

func attempt(r *web.Request) *web.Response {
	if err := auth.Attempt(r, "ada", "secret", false); err != nil {
		return web.Fail(err)
	}

	return web.Text("in")
}

func logout(r *web.Request) *web.Response {
	_ = auth.Login(r, &Member{ID: 1}, false)
	_ = auth.Logout(r)

	return web.Text("")
}

func reset(r *web.Request) *web.Response {
	_, _ = auth.ResetPassword[Member](r, "ada", "token", "secret")

	return web.Text("")
}
