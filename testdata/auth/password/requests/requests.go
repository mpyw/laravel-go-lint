// Package requests holds the forms of the cases.
package requests

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// Register is a form that only validates.
type Register struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *Register) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(8)),
	)
}

// Trimmed lowers its email, and leaves its password.
type Trimmed struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *Trimmed) Normalize() { f.Email = "a@b.c" }

// Hashing sets its password in a method.
type Hashing struct {
	Password string `json:"password"`
}

func (f *Hashing) Hash() { f.Password = "$2a$hash" }

// Outside gives itself to a function, which may set anything.
type Outside struct {
	Password string `json:"password"`
}

func (f *Outside) Prepare() { prepare(f) }

func prepare(f *Outside) { f.Password = "$2a$hash" }
