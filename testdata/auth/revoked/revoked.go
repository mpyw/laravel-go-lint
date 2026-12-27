// Package revoked holds calls of Revoke on tokens that the code wrote itself.
package revoked

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"go.laravel.com/auth"
)

// Token is another name of the framework's type.
type Token = auth.PersonalAccessToken

// Cases always fail, whatever the ID is.
var Cases = []func(ctx context.Context) error{
	func(ctx context.Context) error {
		return auth.PersonalAccessToken{ID: 1}.Revoke(ctx) // want `load the token with auth\.FindToken before revoking it$`
	},
	func(ctx context.Context) error {
		token := auth.PersonalAccessToken{ID: 1}
		return token.Revoke(ctx) // want `load the token with auth\.FindToken before revoking it$`
	},
	func(ctx context.Context) error {
		var token auth.PersonalAccessToken
		token.ID = 1
		_, _ = fmt.Sscan("1", &token.ID)

		return token.Revoke(ctx) // want `load the token with auth\.FindToken before revoking it$`
	},
	func(ctx context.Context) error {
		token := &Token{ID: 1}
		return func() error {
			return token.Revoke(ctx) // want `load the token with auth\.FindToken before revoking it$`
		}()
	},
	func(ctx context.Context) error {
		var token, name = (new(auth.PersonalAccessToken)), "name"
		token.Name = name

		return token.Revoke(ctx) // want `load the token with auth\.FindToken before revoking it$`
	},
	func(ctx context.Context) error {
		return (new(auth.PersonalAccessToken{ID: 1}).Revoke)(ctx) // want `load the token with auth\.FindToken before revoking it$`
	},
}

// Loaded revokes a token of the database, as the report says.
func Loaded[U auth.Authenticatable](ctx context.Context, user *U, id int64) error {
	token, err := auth.FindToken(ctx, user, id)
	if err != nil {
		return err
	}
	if token == nil {
		return errors.New("no such token")
	}

	return token.Revoke(ctx)
}

type holder struct{ auth.PersonalAccessToken }

type revoker struct{ ID int64 }

func (revoker) Revoke(context.Context) error { return nil }

var kept auth.PersonalAccessToken

// Unsure are silent: another token may be there, or the type isn't the framework's.
func Unsure(ctx context.Context, given auth.PersonalAccessToken, created auth.NewAccessToken, all []auth.PersonalAccessToken) (named auth.PersonalAccessToken, err error) {
	var later, decoded, zero auth.PersonalAccessToken
	later = given
	_ = json.Unmarshal([]byte("{}"), &decoded)
	var none *auth.PersonalAccessToken
	if none != nil {
		none = &given
	}
	var nothing *auth.PersonalAccessToken
	first, second := pair()
	var third, fourth = pair()
	pointer := new(given)
	var held any = given
	println(zero.Can("read"))
	for _, token := range all {
		err = token.Revoke(ctx)
	}
	made := func() auth.PersonalAccessToken { return given }()
	negative := -zero.ID
	_ = negative
	for _, revoke := range []func(context.Context) error{
		given.Revoke, later.Revoke, decoded.Revoke, zero.Revoke,
	} {
		_ = revoke(ctx)
	}
	switch held := held.(type) {
	case auth.PersonalAccessToken:
		_ = held.Revoke(ctx)
	}
	_ = given.Revoke(ctx)
	_ = named.Revoke(ctx)
	_ = later.Revoke(ctx)
	_ = decoded.Revoke(ctx)
	_ = none.Revoke(ctx)
	_ = nothing.Revoke(ctx)
	_ = first.Revoke(ctx)
	_ = second.Revoke(ctx)
	_ = third.Revoke(ctx)
	_ = fourth.Revoke(ctx)
	_ = pointer.Revoke(ctx)
	_ = made.Revoke(ctx)
	_ = kept.Revoke(ctx)
	_ = created.Token.Revoke(ctx)
	_ = all[0].Revoke(ctx)
	_ = holder{given}.Revoke(ctx)
	_ = revoker{1}.Revoke(ctx)
	_ = (*pointer).Revoke(ctx)
	_ = auth.PersonalAccessToken.Revoke(given, ctx)

	return named, err
}

func pair() (_, _ auth.PersonalAccessToken) { return }
