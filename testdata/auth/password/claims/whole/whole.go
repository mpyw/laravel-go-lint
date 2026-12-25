// Package whole logs in users that it reads whole, with their secrets.
package whole

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"example.com/app/auth/password/models"
)

// Guard logs in the first user.
var Guard = auth.Via(Find)

// Find gives the first user.
func Find(r *web.Request) (*models.User, error) {
	user, err := model.Query[models.User]().First(r)

	return auth.Found(&user, err)
}

// As logs a user in, or nobody, for the code that it gives a context.
func As(ctx context.Context, id int64) (context.Context, error) {
	user, err := model.Find[models.User](ctx, id)
	if err != nil {
		return auth.WithUser[models.User](ctx, nil), err
	}

	return auth.WithUser(ctx, &user), nil
}

// Me answers with the logged-in user.
func Me(r *web.Request) *web.Response {
	return web.JSON(r.User[models.User]()) // want `models\.User\.Password` `models\.User\.RememberToken`
}
