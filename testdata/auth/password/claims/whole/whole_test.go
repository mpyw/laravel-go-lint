package whole

import (
	"testing"

	"go.laravel.com/auth"

	"example.com/app/auth/password/claims"
	"example.com/app/auth/password/models"
)

// A test logs in whom it wants, and imports what the program doesn't.
func TestMe(t *testing.T) {
	ctx := auth.WithUser(claims.As(t.Context()), &models.User{ID: 1})
	t.Log(ctx)
}
