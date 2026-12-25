package excluding

import (
	"testing"

	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"example.com/app/route/excluded/echo"
)

// A test may leave one out to show that it runs all the same.
func TestWithout(t *testing.T) {
	routing.New().Get("/cors", echo.Echo).Without(middleware.HandleCORS{})
}
