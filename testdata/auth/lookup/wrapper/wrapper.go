// Package wrapper holds a Users that adapts any other, so that no lookup of the package is
// certain to be auth's.
package wrapper

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/model"

	"example.com/app/auth/lookup"
)

// Rows gives the error of its query as it is.
type Rows struct{ auth.ModelUsers[lookup.Member] }

func (Rows) Find(ctx context.Context, id string) (*lookup.Member, error) {
	member, err := model.Find[lookup.Member](ctx, id)

	return &member, err
}

// Adapter passes the error of another Users to auth.Found.
type Adapter struct{ auth.Users[lookup.Member] }

func (a Adapter) Find(ctx context.Context, id string) (*lookup.Member, error) {
	return auth.Found(a.Users.Find(ctx, id))
}

// Provider gives Rows to auth as it is, but Adapter may be given one too.
var Provider = laravel.Users[lookup.Member](Rows{})

// Users is a Rows in an Adapter.
func Users() auth.Users[lookup.Member] { return Adapter{Rows{}} }
