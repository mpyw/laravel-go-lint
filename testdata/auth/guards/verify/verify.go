// Package verify holds the cases of auth.VerifyEmail for user types whose providers can or
// can't store a verification. verifyapp is its command, which has the reports.
package verify

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/auth"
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

type lacking struct{ users[Lacking] }

type misshaped struct{ users[Misshaped] }

func (misshaped) MarkEmailAsVerified(context.Context, Misshaped) error { return nil }

type pointed struct{ users[Pointed] }

func (*pointed) MarkEmailAsVerified(context.Context, *Pointed) error { return nil }

type stored struct{ users[Stored] }

func (stored) MarkEmailAsVerified(context.Context, *Stored) error { return nil }

var held auth.Users[Held] = users[Held]{}

var unasked = users[Unasked]{}

// Options gives each user type its provider.
var Options = laravel.Options{Users: []laravel.UserProvider{
	laravel.Users[Lacking](lacking{}),
	laravel.Users[Misshaped](misshaped{}),
	laravel.Users[Pointed](pointed{}),
	laravel.Users[Stored](stored{}),
	laravel.Users[Unasked](unasked),
	laravel.Users(held),
}}

// Cases verify the address of each user type, in the order of their providers in Options.
var Cases = []func(r *web.Request) error{
	func(r *web.Request) error { _, err := auth.VerifyEmail[Lacking](r); return err },
	func(r *web.Request) error { _, err := auth.VerifyEmail[Misshaped](r); return err },
	func(r *web.Request) error { _, err := auth.VerifyEmail[Pointed](r); return err },
	func(r *web.Request) error { _, err := auth.VerifyEmail[Stored](r); return err },
	func(r *web.Request) error { _, err := auth.VerifyEmail[Held](r); return err },
}
