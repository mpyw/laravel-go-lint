// Package anyone logs in a user of any type, whose secrets it can't know.
package anyone

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"example.com/app/auth/password/models"
)

// As logs a user in for the code that it gives a context.
func As[U auth.Authenticatable](ctx context.Context, user *U) context.Context {
	return auth.WithUser(ctx, user)
}

// Me answers with the logged-in user.
func Me(r *web.Request) *web.Response { return web.JSON(r.User[models.User]()) }
