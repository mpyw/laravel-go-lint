package enrolling

import (
	"go.laravel.com/auth"

	"example.com/app/auth/enrolling/secrets"
)

// Note isn't a user.
type Note struct{ ID int64 }

func (*Note) TwoFactorCredentials() *auth.TwoFactorCredentials { return nil }

func (*Note) TwoFactorAccount() string { return "" }

// Pointed is a user only as a pointer.
type Pointed struct{ secrets.Secrets }

func (*Pointed) AuthIdentifier() string { return "1" }

func (*Pointed) AuthPassword() string { return "" }

func (*Pointed) AuthRememberToken() string { return "" }

// Unfinished lacks one of the two methods.
type Unfinished struct{ Identity }

func (*Unfinished) TwoFactorCredentials() *auth.TwoFactorCredentials { return nil }

// Other has a method of its own under the name.
type Other struct{ Identity }

func (*Other) TwoFactorCredentials() *auth.TwoFactorCredentials { return nil }

func (*Other) TwoFactorAccount() (string, error) { return "", nil }

// Same is another name of a type that has the reports.
type Same = User

// Authenticatable is an interface.
type Authenticatable interface{ auth.TwoFactorAuthenticatable }

const limit = 1

func count() int { return limit }

var _ = count

// Later gets its methods in a test file.
type Later struct{ Identity }
