package unshown

import (
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/web"
)

// A test may show what is sent.
func TestToken(t *testing.T) {
	_ = func(r *web.Request) *web.Response {
		token, _ := auth.CreateToken(r, member, "phone")
		return web.JSON(token)
	}
}
