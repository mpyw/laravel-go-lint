// Package verify holds the cases of auth.VerifyEmail for user types whose providers can or
// can't store a verification. verifyapp is its command, which has the reports.
package verify

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Lacking's provider has no MarkEmailAsVerified.
type Lacking struct{ ID int64 }

// Misshaped's provider has a MarkEmailAsVerified of another signature.
type Misshaped struct{ ID int64 }

// Pointed's provider has MarkEmailAsVerified on its pointer, and is given as a value.
type Pointed struct{ ID int64 }

// Stored's provider stores verifications.
type Stored struct{ ID int64 }

// Unasked's provider lacks the method, and no code verifies its address.
type Unasked struct{ ID int64 }

// Held's provider is of an interface.
type Held struct{ ID int64 }

func (Lacking) AuthIdentifier() string       { return "1" }
func (Lacking) AuthPassword() string         { return "" }
func (Lacking) AuthRememberToken() string    { return "" }
func (Lacking) HasVerifiedEmail() bool       { return false }
func (Lacking) EmailForVerification() string { return "a@example.com" }

func (Misshaped) AuthIdentifier() string       { return "1" }
func (Misshaped) AuthPassword() string         { return "" }
func (Misshaped) AuthRememberToken() string    { return "" }
func (Misshaped) HasVerifiedEmail() bool       { return false }
func (Misshaped) EmailForVerification() string { return "a@example.com" }

func (Pointed) AuthIdentifier() string       { return "1" }
func (Pointed) AuthPassword() string         { return "" }
func (Pointed) AuthRememberToken() string    { return "" }
func (Pointed) HasVerifiedEmail() bool       { return false }
func (Pointed) EmailForVerification() string { return "a@example.com" }

func (Stored) AuthIdentifier() string       { return "1" }
func (Stored) AuthPassword() string         { return "" }
func (Stored) AuthRememberToken() string    { return "" }
func (Stored) HasVerifiedEmail() bool       { return false }
func (Stored) EmailForVerification() string { return "a@example.com" }

func (Unasked) AuthIdentifier() string    { return "1" }
func (Unasked) AuthPassword() string      { return "" }
func (Unasked) AuthRememberToken() string { return "" }

func (Held) AuthIdentifier() string       { return "1" }
func (Held) AuthPassword() string         { return "" }
func (Held) AuthRememberToken() string    { return "" }
func (Held) HasVerifiedEmail() bool       { return false }
func (Held) EmailForVerification() string { return "a@example.com" }

type users[U auth.Authenticatable] struct{ user U }

func (u users[U]) Find(context.Context, string) (*U, error)         { return &u.user, nil }
func (u users[U]) FindForLogin(context.Context, string) (*U, error) { return &u.user, nil }
func (u users[U]) FindByEmail(context.Context, string) (*U, error)  { return &u.user, nil }
func (users[U]) UpdatePassword(context.Context, *U, string) error   { return nil }
func (users[U]) UpdateRememberToken(context.Context, *U, string) error {
	return nil
}

// Lacks can't store a verification.
type Lacks struct{ users[Lacking] }

// Misshapes has the method for a value.
type Misshapes struct{ users[Misshaped] }

// MarkEmailAsVerified has another signature than the framework asks for.
func (Misshapes) MarkEmailAsVerified(context.Context, Misshaped) error { return nil }

// Points has the method on its pointer.
type Points struct{ users[Pointed] }

// MarkEmailAsVerified stores nothing.
func (*Points) MarkEmailAsVerified(context.Context, *Pointed) error { return nil }

// Stores can store a verification.
type Stores struct{ users[Stored] }

// MarkEmailAsVerified stores nothing.
func (Stores) MarkEmailAsVerified(context.Context, *Stored) error { return nil }

// Users is a provider whose type isn't known.
var Users auth.Users[Held] = users[Held]{}

// Unasks is the provider of Unasked.
type Unasks struct{ users[Unasked] }

// Routes verifies the address of each user type.
func Routes(route *routing.Router, _ *config.Config) {
	route.Get("/lacking", VerifyLacking)
	route.Get("/lacking/again", VerifyLacking)
	route.Get("/again", again)
	route.Get("/misshaped", VerifyMisshaped)
	route.Get("/pointed", VerifyPointed)
	route.Get("/stored", VerifyStored)
	route.Get("/held", held)
}

// VerifyLacking verifies a Lacking.
func VerifyLacking(r *web.Request) *web.Response { return answer(auth.VerifyEmail[Lacking](r)) }

func again(r *web.Request) *web.Response { return answer(auth.VerifyEmail[Lacking](r)) }

// VerifyMisshaped verifies a Misshaped.
func VerifyMisshaped(r *web.Request) *web.Response { return answer(auth.VerifyEmail[Misshaped](r)) }

// VerifyPointed verifies a Pointed.
func VerifyPointed(r *web.Request) *web.Response { return answer(auth.VerifyEmail[Pointed](r)) }

// VerifyStored verifies a Stored.
func VerifyStored(r *web.Request) *web.Response { return answer(auth.VerifyEmail[Stored](r)) }

func held(r *web.Request) *web.Response { return answer(auth.VerifyEmail[Held](r)) }

func answer[U any](_ *U, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}

	return web.Text("")
}
