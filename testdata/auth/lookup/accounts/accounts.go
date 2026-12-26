// Package accounts holds Users that it doesn't give to auth itself. Other packages do, or
// wrap them first.
package accounts

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	"example.com/app/auth/lookup"
)

// Users gives the error of each query as it is. In FindForLogin, auth.Found would log a
// banned member in, so only Find has a report.
type Users struct{ auth.ModelUsers[lookup.Member] }

func (Users) Find(ctx context.Context, id string) (*lookup.Member, error) {
	member, err := model.Find[lookup.Member](ctx, id)

	return &member, err
}

func (Users) FindForLogin(ctx context.Context, login string) (*lookup.Member, error) {
	member, err := model.Query[lookup.Member]().Where("email", "=", login).First(ctx)
	if err == nil {
		if !member.Banned {
			return &member, nil
		}
	}

	return nil, err
}

// Staff is a Users of which another package gives only a wrapper to auth.
type Staff struct{ auth.ModelUsers[lookup.Member] }

func (*Staff) Find(ctx context.Context, id string) (*lookup.Member, error) {
	member, err := model.Find[lookup.Member](ctx, id)

	return &member, err
}

// Paged is a Users that auth is given in a package that calls it too.
type Paged struct{ auth.ModelUsers[lookup.Member] }

func (Paged) Find(ctx context.Context, id string) (*lookup.Member, error) {
	member, err := model.Find[lookup.Member](ctx, id)

	return &member, err
}
