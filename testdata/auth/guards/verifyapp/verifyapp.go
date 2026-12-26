// Command verifyapp is the program of package verify, with a provider of its own.
package main

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"example.com/app/auth/guards/verify"
)

// Member's provider, which this package registers, has no MarkEmailAsVerified.
type Member struct{ ID int64 }

func (Member) AuthIdentifier() string       { return "1" }
func (Member) AuthPassword() string         { return "" }
func (Member) AuthRememberToken() string    { return "" }
func (Member) HasVerifiedEmail() bool       { return false }
func (Member) EmailForVerification() string { return "a@example.com" }

type members struct{}

func (members) Find(context.Context, string) (*Member, error)              { return nil, nil }
func (members) FindForLogin(context.Context, string) (*Member, error)      { return nil, nil }
func (members) FindByEmail(context.Context, string) (*Member, error)       { return nil, nil }
func (members) UpdatePassword(context.Context, *Member, string) error      { return nil }
func (members) UpdateRememberToken(context.Context, *Member, string) error { return nil }

var options = laravel.Options{Users: []laravel.UserProvider{
	laravel.Users[Member](members{}), // want `VerifyEmail stores the verification with the application's Users, but main\.members has no MarkEmailAsVerified method: add one, or embed auth\.ModelUsers`
}}

func handle(r *web.Request) {
	_, _ = auth.VerifyEmail[Member](r)
}

func main() { // want `^VerifyEmail stores the verification with the application's Users, but verify\.lacking has no MarkEmailAsVerified method: add one, or embed auth\.ModelUsers(?<hint> \(laravel\.Users at example\.com/app/auth/guards/verify/verify\.go:95\))$` `^VerifyEmail stores the verification with the application's Users, but verify\.misshaped has no MarkEmailAsVerified method: add one, or embed auth\.ModelUsers(?<hint> \(laravel\.Users at example\.com/app/auth/guards/verify/verify\.go:96\))$` `^VerifyEmail stores the verification with the application's Users, but verify\.pointed has no MarkEmailAsVerified method: add one, or embed auth\.ModelUsers(?<hint> \(laravel\.Users at example\.com/app/auth/guards/verify/verify\.go:97\))$`
	_, _, _, _ = options, handle, verify.Options, verify.Cases
}
