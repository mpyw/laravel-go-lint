// Package enrolling holds user types with the methods for two-factor authentication.
package enrolling

import (
	"go.laravel.com/auth"

	"example.com/app/auth/enrolling/secrets"
)

// User has both methods on its pointer.
type User struct {
	Identity
	Credentials *auth.TwoFactorCredentials
}

func (u *User) TwoFactorCredentials() *auth.TwoFactorCredentials { return u.Credentials } // want `^auth\.EnableTwoFactor fails for an enrolling\.User, and its logins never ask for a code, since its TwoFactorCredentials method has a pointer receiver and the user is a value: give the method a value receiver$`

func (u *User) TwoFactorAccount() string { return "ada" } // want `^auth\.EnableTwoFactor fails for an enrolling\.User, and its logins never ask for a code, since its TwoFactorAccount method has a pointer receiver and the user is a value: give the method a value receiver$`

// Half has one of them on its pointer, which is as bad.
type Half struct {
	Identity
	Credentials *auth.TwoFactorCredentials
}

func (h Half) TwoFactorCredentials() *auth.TwoFactorCredentials { return h.Credentials }

func (h *Half) TwoFactorAccount() string { return "ada" } // want `^auth\.EnableTwoFactor fails for an enrolling\.Half, and its logins never ask for a code, since its TwoFactorAccount method has a pointer receiver and the user is a value: give the method a value receiver$`

// Member has the methods of a type of another package.
type Member struct { // want `^auth\.EnableTwoFactor fails for an enrolling\.Member, and its logins never ask for a code, since its TwoFactorCredentials method has a pointer receiver and the user is a value: give the TwoFactorCredentials method of secrets\.Secrets a value receiver$` `^auth\.EnableTwoFactor fails for an enrolling\.Member, and its logins never ask for a code, since its TwoFactorAccount method has a pointer receiver and the user is a value: give the TwoFactorAccount method of secrets\.Secrets a value receiver$`
	Identity
	secrets.Secrets
}

// Account is what Client and Partner embed. Its methods have one report each.
type Account struct{ Credentials *auth.TwoFactorCredentials }

func (a *Account) TwoFactorCredentials() *auth.TwoFactorCredentials { return a.Credentials } // want `^auth\.EnableTwoFactor fails for an enrolling\.Client, and its logins never ask for a code, since its TwoFactorCredentials method has a pointer receiver and the user is a value: give the TwoFactorCredentials method of enrolling\.Account a value receiver$`

// TwoFactorAccount is fine as it is.
func (Account) TwoFactorAccount() string { return "ada" }

// Client is a user type.
type Client struct {
	Identity
	Account
}

// Partner is another.
type Partner struct {
	Identity
	Account
}

// Admin embeds a user type, which has the reports.
type Admin struct {
	User
	Level int
}

// Right has both on its value, as the reports say.
type Right struct {
	Identity
	Credentials *auth.TwoFactorCredentials
}

func (r Right) TwoFactorCredentials() *auth.TwoFactorCredentials { return r.Credentials }

func (r Right) TwoFactorAccount() string { return "ada" }

// Shared embeds a pointer, so its value has the methods too.
type Shared struct {
	Identity
	*secrets.Secrets
}

// Identity has the methods of a user.
type Identity struct{ ID int64 }

// AuthIdentifier is the same for each.
func (Identity) AuthIdentifier() string { return "1" }

// AuthPassword is the hash that Password has.
func (Identity) AuthPassword() string { return Password }

// AuthRememberToken is empty.
func (Identity) AuthRememberToken() string { return "" }

// Password is the hash of the password of each user.
var Password string
