package cors

import (
	"testing"

	"go.laravel.com/middleware"
	"go.laravel.com/web"
)

// A test may open what it likes.
func TestCORS(t *testing.T) {
	t.Run("every origin", func(*testing.T) {
		var s web.Stack
		s.Replace(middleware.HandleCORS{AllowCredentials: true})
	})
}
