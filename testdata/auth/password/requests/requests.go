// Package requests holds the forms of the cases.
package requests

import (
	"encoding/json/jsontext"
	"encoding/json/v2"

	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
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

// Invite may leave the password out, for a user who sets it later.
type Invite struct {
	Email    string  `json:"email"`
	Password *string `json:"password"`
}

func (f *Invite) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Min(8)).Label("secret"),
	)
}

// Edit may leave the password as it is.
type Edit struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *Edit) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required), rule.Field(&f.Password, rule.Confirmed, rule.Password.Min(12).Symbols(), hash.Password))
}

// Pattern takes a hash by its rules.
type Pattern struct {
	Password string `json:"password"`
}

func (f *Pattern) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, rule.StartsWith("$2")))
}

// Named takes a hash by the name of its field.
type Named struct {
	PasswordHash string `json:"password"`
}

// Tagged takes a hash by the name in its JSON.
type Tagged struct {
	Password string `json:"encrypted_password"`
}

// ImportedUser is a row of another application.
type ImportedUser struct {
	Password string `json:"password"`
}

// Listed has rules that are made elsewhere.
type Listed struct {
	Password string `json:"password"`
}

func (f *Listed) Rules() validation.Rules { return listed(f) }

func listed(f *Listed) validation.Rules { return validation.For(f, rule.Field(&f.Password)) }

// Built has rules that are made in steps.
type Built struct {
	Password string `json:"password"`
}

func (f *Built) Rules() validation.Rules {
	fields := []validation.FieldRules{rule.Field(&f.Password, rule.StartsWith("$2"))}

	return validation.For(f, fields...)
}

// Unnamed has rules whose receiver has no name.
type Unnamed struct {
	Password string `json:"password"`
}

func (*Unnamed) Rules() validation.Rules { return validation.Rules{} }

// Based embeds the rules of an email.
type Based struct {
	Base
	Password string `json:"password"`
}

// Base has an email.
type Base struct {
	Email string `json:"email"`
}

func (f *Base) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required))
}

// Checked hashes the password as the framework asks who may send it.
type Checked struct {
	Password string `json:"password"`
}

// Authorize lets everyone in.
func (f *Checked) Authorize(r *web.Request) error {
	hashed, err := hash.Make(r, f.Password)
	f.Password = hashed

	return err
}

// Selfmade reads its own JSON, and hashes the password as it does.
type Selfmade struct {
	Password string `json:"password"`
}

// UnmarshalJSON hashes what it reads.
func (f *Selfmade) UnmarshalJSON(data []byte) error {
	type plain Selfmade
	if err := json.Unmarshal(data, (*plain)(f)); err != nil {
		return err
	}

	return f.hash()
}

func (f *Selfmade) hash() error {
	hashed, err := hash.Hasher{Rounds: hash.MinRounds}.Make(f.Password)
	f.Password = hashed

	return err
}

// Streamed does so from a stream of tokens.
type Streamed struct {
	Password string `json:"password"`
}

// UnmarshalJSONFrom hashes what it reads.
func (f *Streamed) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	type plain Streamed
	if err := json.UnmarshalDecode(decoder, (*plain)(f)); err != nil {
		return err
	}
	hashed, err := hash.Hasher{Rounds: hash.MinRounds}.Make(f.Password)
	f.Password = hashed

	return err
}

// Texted reads a JSON string as the password.
type Texted struct {
	Password string `json:"password"`
}

// UnmarshalText hashes what it reads.
func (f *Texted) UnmarshalText(text []byte) error {
	hashed, err := hash.Hasher{Rounds: hash.MinRounds}.Make(string(text))
	f.Password = hashed

	return err
}
