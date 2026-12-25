package cors

import (
	"testing"

	"go.laravel.com/middleware"
	"go.laravel.com/web"
)

// A test may open what it likes.
func TestCORS(*testing.T) {
	var s web.Stack
	s.Replace(middleware.HandleCORS{AllowCredentials: true})
}
