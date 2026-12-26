package crypto_test

import (
	"testing"

	"go.laravel.com/crypt"
	"go.laravel.com/hash"
)

// A test may give a setting to see it refused.
func TestRefused(t *testing.T) {
	_, _ = hash.Hasher{Rounds: 2}.Make("secret")
	_, _ = crypt.New("", crypt.AES256CBC)
}
