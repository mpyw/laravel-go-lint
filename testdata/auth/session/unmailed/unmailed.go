// Package unmailed holds a program whose user model has no email column, and whose users
// auth.ModelUsers looks up. unmailedapp is its command, which has the reports.
package unmailed

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/mail"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Member has no email column.
type Member struct {
	ID     int64
	Handle string
}

func (Member) AuthIdentifier() string    { return "1" }
func (Member) AuthPassword() string      { return "" }
func (Member) AuthRememberToken() string { return "" }
func (*Member) MailAddress() mail.Address {
	return mail.Address{Email: "a@example.com"}
}

// Middleware logs members in by the column that auth takes without a Username.
func Middleware(m *laravel.Middleware, _ *config.Config) {
	m.Web.Append(auth.Session[Member]{})
}

func send(context.Context, *Member, string) error { return nil }

// keep reads what a lookup gives.
func keep[T any](T, error) {}

// Routes looks users up. The oracle requests each route that Cases names.
func Routes(route *routing.Router, _ *config.Config) {
	route.Get("/attempt", attempt)
	route.Prefix("/passwords").Group(passwords)
}

// passwords is given the router by Routes.
func passwords(route *routing.Router) {
	route.Get("/validate", validate)
	route.Get("/send-with", func(r *web.Request) *web.Response {
		_ = auth.SendResetLinkWith(r, "a", send)

		return web.Text("")
	})
	route.Get("/send", Resets{}.Send)
	route.Get("/check", check)
	route.Get("/reset", reset)
}

// Cases are the routes that panic.
var Cases = []string{"/attempt", "/passwords/validate", "/passwords/send-with", "/passwords/send", "/passwords/check", "/passwords/reset"}

func attempt(r *web.Request) *web.Response {
	_ = auth.Attempt(r, "a", "secret", false)

	return web.Text("")
}

func validate(r *web.Request) *web.Response {
	keep(auth.Validate[Member](r, "a", "secret"))

	return web.Text("")
}

// Resets has a handler that is a method.
type Resets struct{}

// Send emails a link.
func (Resets) Send(r *web.Request) *web.Response {
	_ = auth.SendResetLink[Member, *Member](r, "a")

	return web.Text("")
}

func check(r *web.Request) *web.Response {
	keep(auth.ValidateResetToken[Member](r, "a", "token"))

	return web.Text("")
}

func reset(r *web.Request) *web.Response {
	keep(auth.ResetPassword[Member](r, "a", "token", "secret"))

	return web.Text("")
}
