package enrolling

import (
	"testing"

	"go.laravel.com/auth"
)

// Tested is a user type of a test.
type Tested struct{ Identity }

func (*Tested) TwoFactorCredentials() *auth.TwoFactorCredentials { return nil }

func (*Tested) TwoFactorAccount() string { return "" }

// Later has its methods in a test.
func (*Later) TwoFactorCredentials() *auth.TwoFactorCredentials { return nil }

func (*Later) TwoFactorAccount() string { return "" }

func TestUsers(*testing.T) { _, _ = Tested{}, Later{} }
