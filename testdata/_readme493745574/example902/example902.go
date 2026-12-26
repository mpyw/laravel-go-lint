package example902

import (
	"context"

	"go.laravel.com/crypt"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type Link struct{ Token string }

func keyedHash(value string) string { return value }

type Account struct {
	ID        int64
	Token     crypt.Encrypted[string] `db:"github_token"`
	TokenHash string
}

var (
	ctx   context.Context
	token string
	_     = model.Query[Account]
	_     = []any{ctx, token, keyedHash, rule.Required}
	_     validation.Rules
)

func (f *Link) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Func(unused)),
	)
}

func unused(
	ctx context.Context,
	field validation.Field,
) error {
	taken, err := model.Query[Account]().
		WhereEq("token_hash", keyedHash(field.String())).
		Exists(ctx)
	if err != nil || !taken {
		return err
	}

	return field.Fail("The :attribute has already been taken.")
}
