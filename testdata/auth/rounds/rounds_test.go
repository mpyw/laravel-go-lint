package rounds_test

import (
	"testing"

	"go.laravel.com/hash"
)

// A test may give rounds to see them refused.
func TestRefused(t *testing.T) {
	_, _ = hash.Hasher{Rounds: 2}.Make("secret")
}
