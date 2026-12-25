package unenforced

import (
	"context"
	"testing"

	"go.laravel.com/auth"
)

// TestNoGuard calls a check to see it panic, which no analyzer reports.
func TestNoGuard(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("a check without a guard doesn't panic")
		}
	}()
	_ = auth.Authorize(context.Background(), Owner())
}
