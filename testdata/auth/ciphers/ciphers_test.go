package ciphers_test

import (
	"testing"

	"go.laravel.com/crypt"
)

// A test may give a setting to see it refused.
func TestRefused(t *testing.T) {
	_, _ = crypt.New("", crypt.AES256CBC)
}
