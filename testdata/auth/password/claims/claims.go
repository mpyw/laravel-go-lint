// Package claims logs users in that it makes of the claims of a token, without their
// secrets.
package claims

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"example.com/app/auth/password/models"
)

// Guard logs in the user of a token, or of a second one.
var Guard = auth.Via(token).Or(func(*web.Request) (*models.User, error) {
	user := &models.User{ID: 2}

	return user, nil
})

func token(r *web.Request) (*models.User, error) {
	id := func() int64 { return 1 }
	if r.FormValue("guest") != "" {
		return nil, nil
	}

	return &models.User{ID: id(), Name: "Taylor"}, nil
}

// Members logs in a member of another type, whose password it doesn't name.
var Members = auth.Via(func(*web.Request) (member *models.Member, err error) {
	member = &models.Member{}

	return
})

// As logs a user in for the code that it gives a context.
func As(ctx context.Context) context.Context {
	return auth.WithUser(ctx, &models.Linked{Credentials: &models.Credentials{ID: 1}})
}

// Aside logs in a user whose type has no name.
func Aside(ctx context.Context) context.Context {
	return auth.WithUser(ctx, &struct{ models.User }{})
}

// Me answers with the logged-in user.
func Me(r *web.Request) *web.Response { return web.JSON(r.User[models.User]()) }
