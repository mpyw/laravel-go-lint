package accounts

import (
	"testing"

	"go.laravel.com"

	"example.com/app/auth/lookup"
)

// A test gives a Users to auth, which isn't what the application does.
func TestUsers(*testing.T) { _ = laravel.Users[lookup.Member](Users{}) }
