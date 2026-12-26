// Package token holds the user of a login by hand, for the cases of package signedin.
package token

// An Owner is the user of a token.
type Owner struct{ ID int64 }

// AuthIdentifier identifies the owner.
func (Owner) AuthIdentifier() string { return "1" }

// AuthPassword isn't read.
func (Owner) AuthPassword() string { return "" }

// AuthRememberToken isn't read.
func (Owner) AuthRememberToken() string { return "" }

// A Shared is a user with two type arguments.
type Shared[A, B any] struct {
	Owner
	With A
	For  B
}
