// Package unmailed holds a program whose user model has no email column, and whose users
// auth.ModelUsers looks up. unmailedapp is its command, which has the reports.
package unmailed

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/mail"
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

// Cases are the lookups, which each run in a request.
var Cases = []func(r *web.Request){
	func(r *web.Request) { _ = auth.Attempt(r, "a", "secret", false) },
	func(r *web.Request) { keep(auth.Validate[Member](r, "a", "secret")) },
	func(r *web.Request) { _ = auth.SendResetLinkWith(r, "a", send) },
	func(r *web.Request) { _ = auth.SendResetLink[Member, *Member](r, "a") },
	func(r *web.Request) { keep(auth.ValidateResetToken[Member](r, "a", "token")) },
	func(r *web.Request) { keep(auth.ResetPassword[Member](r, "a", "token", "secret")) },
}
