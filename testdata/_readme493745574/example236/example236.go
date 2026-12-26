package main // example236

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

type Clerk struct {
	ID    int64
	Email string
}

func (Clerk) AuthIdentifier() string    { return "" }
func (Clerk) AuthPassword() string      { return "" }
func (Clerk) AuthRememberToken() string { return "" }

type clerks struct{ auth.ModelUsers[Clerk] }

type Staff struct {
	ID     int64
	Handle string
}

func (Staff) AuthIdentifier() string    { return "" }
func (Staff) AuthPassword() string      { return "" }
func (Staff) AuthRememberToken() string { return "" }

type staffUsers struct{ auth.ModelUsers[Staff] }

func (staffUsers) FindByEmail(context.Context, string) (*Staff, error) { return nil, nil }

type Keyed struct {
	ID    int64 `db:"staff_id"`
	Email string
}

func (Keyed) AuthIdentifier() string    { return "" }
func (Keyed) AuthPassword() string      { return "" }
func (Keyed) AuthRememberToken() string { return "" }

type keyedUsers struct{ auth.ModelUsers[Keyed] }

func (keyedUsers) UpdateRememberToken(context.Context, *Keyed, string) error { return nil }

type Verified struct{ ID int64 }

func (Verified) AuthIdentifier() string       { return "" }
func (Verified) AuthPassword() string         { return "" }
func (Verified) AuthRememberToken() string    { return "" }
func (Verified) HasVerifiedEmail() bool       { return false }
func (Verified) EmailForVerification() string { return "" }

type lookups struct{}

func (lookups) Find(context.Context, string) (*Verified, error)                { return nil, nil }
func (lookups) FindForLogin(context.Context, string) (*Verified, error)        { return nil, nil }
func (lookups) FindByEmail(context.Context, string) (*Verified, error)         { return nil, nil }
func (lookups) UpdatePassword(context.Context, *Verified, string) error        { return nil }
func (lookups) UpdateRememberToken(context.Context, *Verified, string) error   { return nil }

var (
	_ *config.Config
	_ *web.Request
	_ *routing.Router
	_ *laravel.Options
)

func main() {
	laravel.Run(laravel.Options{
		Routes:     laravel.Routes{Web: routes},
		Middleware: staff,
		Users: []laravel.UserProvider{
			laravel.Users[Staff](staffUsers{auth.ModelUsers[Staff]{Username: "handle"}}),
		},
	})
}

func staff(m *laravel.Middleware, _ *config.Config) {
	m.Web.Append(auth.Session[Staff]{Username: "handle"})
}

func routes(route *routing.Router, _ *config.Config) { route.Post("/reset", reset) }

func reset(r *web.Request) *web.Response {
	if _, err := auth.ResetPassword[Staff](r, "ada", "token", "secret"); err != nil {
		return web.Fail(err)
	}

	return web.Text("Done")
}
