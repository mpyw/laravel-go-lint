// Package kernel holds the guard and the handlers that several commands share. Only those
// that run them can have a report, and web gives them what they need.
package kernel

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Version is what a command may print.
const Version = "1"

// Member has no column that auth.ModelUsers reads.
type Member struct {
	ID     int64 `db:"member_id"`
	Handle string
}

func (Member) AuthIdentifier() string    { return "1" }
func (Member) AuthPassword() string      { return "" }
func (Member) AuthRememberToken() string { return "" }

// HasVerifiedEmail is false.
func (Member) HasVerifiedEmail() bool { return false }

// EmailForVerification is an address.
func (Member) EmailForVerification() string { return "a" }

// Members finds nobody, and can't store a verification.
type Members struct{}

// Find finds nobody.
func (Members) Find(context.Context, string) (*Member, error) { return nil, nil }

// FindForLogin finds nobody.
func (Members) FindForLogin(context.Context, string) (*Member, error) { return nil, nil }

// FindByEmail finds nobody.
func (Members) FindByEmail(context.Context, string) (*Member, error) { return nil, nil }

// UpdatePassword stores nothing.
func (Members) UpdatePassword(context.Context, *Member, string) error { return nil }

// UpdateRememberToken stores nothing.
func (Members) UpdateRememberToken(context.Context, *Member, string) error { return nil }

// Verifier can store a verification.
type Verifier struct{ Members }

// MarkEmailAsVerified stores nothing.
func (Verifier) MarkEmailAsVerified(context.Context, *Member) error { return nil }

// Middleware logs members in.
func Middleware(m *laravel.Middleware, _ *config.Config) { m.Web.Append(auth.Session[Member]{}) }

// Routes has a route for each call.
func Routes(route *routing.Router, _ *config.Config) { route.Get("/all", All) }

// Options are those that commands may start from.
func Options() laravel.Options { return laravel.Options{Middleware: Middleware} }

// Provided are options with a provider.
func Provided() laravel.Options {
	return laravel.Options{
		Middleware: Middleware,
		Routes:     laravel.Routes{Web: Routes},
		Users:      []laravel.UserProvider{laravel.Users[Member](Verifier{})},
	}
}

// Unprovided are options without one, which no command runs as they are.
func Unprovided() laravel.Options {
	return laravel.Options{Middleware: Middleware, Routes: laravel.Routes{Web: Routes}}
}

// Prepared are those, to which it adds the provider.
func Prepared() laravel.Options {
	options := Unprovided()
	options.Users = []laravel.UserProvider{laravel.Users[Member](Verifier{})}

	return options
}

// All makes each call that a provider serves.
func All(r *web.Request) *web.Response {
	_ = auth.Attempt(r, "a", "b", false)
	_ = auth.Logout(r)
	_, _ = auth.Validate[Member](r, "a", "b")
	_, _ = auth.ResetPassword[Member](r, "a", "b", "c")
	_, _ = auth.VerifyEmail[Member](r)

	return web.Text("")
}
