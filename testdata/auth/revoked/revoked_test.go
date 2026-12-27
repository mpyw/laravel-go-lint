package revoked

import (
	"testing"

	"go.laravel.com/auth"
)

// A test may show that nothing is revoked.
func TestRevoke(t *testing.T) {
	if err := (auth.PersonalAccessToken{ID: 1}).Revoke(t.Context()); err == nil {
		t.Error("no error")
	}
}
