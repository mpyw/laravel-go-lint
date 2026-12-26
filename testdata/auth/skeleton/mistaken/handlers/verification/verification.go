// Package verification verifies the addresses of clients.
package verification

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"example.com/app/auth/skeleton/mistaken/models"
)

// Store follows the link of the email.
func Store(r *web.Request) *web.Response {
	if _, err := auth.VerifyEmail[models.Client](r); err != nil {
		return web.Fail(err)
	}

	return web.Text("Thanks")
}
