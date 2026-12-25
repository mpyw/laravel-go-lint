// Package lookup holds the lookups of users that return a query's not-found error.
package lookup

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

// A Member is a user that logs in.
type Member struct {
	ID       int64
	Email    string
	Password string
	Banned   bool
}

func (m Member) AuthIdentifier() string  { return strconv.FormatInt(m.ID, 10) }
func (m Member) AuthPassword() string    { return m.Password }
func (Member) AuthRememberToken() string { return "" }

// A Token is what a request's guard reads.
type Token struct {
	ID     int64
	Secret string
}

// Users looks up with each query, and gives back its error.
type Users struct{ auth.ModelUsers[Member] }

func (Users) Find(ctx context.Context, id string) (*Member, error) {
	member, err := model.Query[Member]().Where("banned", "=", false).Find(ctx, id)

	return &member, err // want `a session of a user who is gone gets a 404 on every page instead of being logged out, since Find returns the query's not-found error: return auth.Found\(&member, err\)`
}

func (Users) FindForLogin(ctx context.Context, login string) (*Member, error) {
	user, err := model.Query[Member]().Where("email", "=", login).First(ctx)
	if err != nil {
		return nil, err // want `a login that no user matches gets a 404 instead of an error on its form, since FindForLogin returns the query's not-found error: return auth.Found\(&user, err\)`
	}

	return &user, nil
}

func (Users) FindByEmail(ctx context.Context, email string) (*Member, error) {
	user, err := model.Query[Member]().Where("email", "=", email).Sole(ctx)
	if err == nil {
		return &user, nil
	}

	return nil, err // want `a password reset for an address that no user has gets a 404, since FindByEmail returns the query's not-found error: return auth.Found\(&user, err\)`
}

// Keyed finds by the key, and parses it first.
type Keyed struct{ auth.ModelUsers[Member] }

func (Keyed) Find(ctx context.Context, id string) (*Member, error) {
	key, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil, nil
	}
	user, err := model.Find[Member](ctx, key)

	return &user, err // want `a session of a user who is gone gets a 404`
}

// Guard reads a token, and then its member.
func Guard(r *web.Request) (*Member, error) {
	token, err := model.Query[Token]().Where("secret", "=", r.BearerToken()).First(r.Context())
	if err != nil {
		return nil, err // want `a request that no user matches gets a 404, not a 401 or a guest's page, since this guard of auth.Via returns the query's not-found error: return nil, nil where errors.Is\(err, sql.ErrNoRows\)`
	}
	member, err := model.Find[Member](r.Context(), token.ID)

	return &member, err // want `this guard of auth.Via returns the query's not-found error: return auth.Found\(&member, err\)`
}

// Via gives Guard, a function literal, and a method value to auth.
func Via() []web.Middleware {
	var keys Keys

	return []web.Middleware{
		auth.Via(Guard),
		auth.Via(Guard).Optional(),
		auth.Via(func(r *web.Request) (*Member, error) {
			member, err := model.Query[Member]().First(r.Context())

			return &member, err // want `this guard of auth.Via returns the query's not-found error`
		}).Or(keys.Member),
	}
}

// Keys has a guard as a method.
type Keys struct{}

func (Keys) Member(r *web.Request) (*Member, error) {
	member, err := model.Find[Member](r.Context(), r.BearerToken())

	return &member, err // want `this guard of auth.Via returns the query's not-found error`
}

// Recorded writes the error again after the query.
type Recorded struct{ auth.ModelUsers[Member] }

func (Recorded) Find(ctx context.Context, id string) (*Member, error) {
	member, err := model.Find[Member](ctx, id)
	if err != nil {
		return nil, err // want `a session of a user who is gone gets a 404`
	}
	err = record(ctx)
	if err != nil {
		return nil, fmt.Errorf("record: %w", err)
	}

	return &member, nil
}

func record(context.Context) error { return nil }

// The lookups below have no report.

// Compared compares the error with more than nil. That of FindByEmail is never equal, since
// the query gives a *db.NotFoundError that wraps sql.ErrNoRows, but the analyzer doesn't tell.
type Compared struct{ auth.ModelUsers[Member] }

func (Compared) Find(ctx context.Context, id string) (*Member, error) {
	member, err := model.Find[Member](ctx, id)
	if err == sql.ErrNoRows {
		return nil, nil
	}

	return &member, err
}

func (Compared) FindForLogin(ctx context.Context, login string) (*Member, error) {
	member, err := model.Query[Member]().Where("email", "=", login).First(ctx)
	if err == nil {
		return &member, nil
	} else {
		if member.Banned {
			return nil, err
		}

		return nil, nil
	}
}

// Stored asks a store of its own.
type Stored struct{ auth.ModelUsers[Member] }

type store struct{}

func (store) First(context.Context) (Member, error) { return Member{}, nil }

func (Stored) Find(ctx context.Context, _ string) (*Member, error) {
	member, err := store{}.First(ctx)

	return &member, err
}

// Numbered takes the key as a number, so it isn't a Users.
type Numbered struct{ auth.ModelUsers[Member] }

func (Numbered) Find(ctx context.Context, id int64) (*Member, error) {
	member, err := model.Find[Member](ctx, id)

	return &member, err
}

// Tokens has the methods of Users, for a type that can't log in.
type Tokens struct{}

func (Tokens) Find(ctx context.Context, id string) (*Token, error) {
	token, err := model.Find[Token](ctx, id)

	return &token, err
}

func (Tokens) FindForLogin(context.Context, string) (*Token, error)      { return nil, nil }
func (Tokens) FindByEmail(context.Context, string) (*Token, error)       { return nil, nil }
func (Tokens) UpdatePassword(context.Context, *Token, string) error      { return nil }
func (Tokens) UpdateRememberToken(context.Context, *Token, string) error { return nil }

// Adapted gives the error to auth.Found, or reads it itself.
type Adapted struct{ auth.ModelUsers[Member] }

func (Adapted) Find(ctx context.Context, id string) (*Member, error) {
	member, err := model.Find[Member](ctx, id)

	return auth.Found(&member, err)
}

func (Adapted) FindForLogin(ctx context.Context, login string) (*Member, error) {
	member, err := model.Query[Member]().Where("email", "=", login).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &member, nil
}

func (Adapted) FindByEmail(ctx context.Context, email string) (*Member, error) {
	member, err := model.Query[Member]().Where("email", "=", email).First(ctx)
	if err != nil {
		return nil, nil
	}

	return &member, err
}

// Wrapped wraps the error, and returns nothing for one.
type Wrapped struct{ auth.ModelUsers[Member] }

func (Wrapped) Find(ctx context.Context, id string) (*Member, error) {
	member, err := model.Find[Member](ctx, id)
	if err != nil {
		return nil, fmt.Errorf("find: %w", err)
	}

	return &member, nil
}

func (Wrapped) FindForLogin(ctx context.Context, login string) (*Member, error) {
	member, err := model.Query[Member]().Where("email", "=", login).First(ctx)
	if err == nil {
		return &member, nil
	} else {
		return nil, nil
	}
}

func (Wrapped) FindByEmail(ctx context.Context, email string) (*Member, error) {
	exists, err := model.Query[Member]().Where("email", "=", email).Exists(ctx)
	if err != nil || !exists {
		return nil, err
	}
	member, err := model.Query[Member]().Where("email", "=", email).First(ctx)

	return &member, err
}

// Deferred changes the error as it returns.
type Deferred struct{ auth.ModelUsers[Member] }

func (Deferred) Find(ctx context.Context, id string) (found *Member, failure error) {
	defer func() {
		if errors.Is(failure, sql.ErrNoRows) {
			found, failure = nil, nil
		}
	}()
	member, err := model.Find[Member](ctx, id)

	return &member, err
}

func (Deferred) FindForLogin(ctx context.Context, login string) (*Member, error) {
	member, err := model.Query[Member]().Where("email", "=", login).First(ctx)
	if err != nil {
		err = hide(err)

		return nil, err
	}

	return &member, nil
}

func (Deferred) FindByEmail(ctx context.Context, email string) (*Member, error) {
	for _, column := range []string{"email", "password"} {
		member, err := model.Query[Member]().Where(column, "=", email).First(ctx)
		if err == nil {
			return &member, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
	}

	return nil, nil
}

func hide(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}

	return err
}

// Branched handles the error in another way in each shape.
type Branched struct{ auth.ModelUsers[Member] }

func (Branched) Find(ctx context.Context, id string) (*Member, error) {
	member, err := model.Find[Member](ctx, id)
	if err != nil {
	}

	return &member, err
}

func (Branched) FindForLogin(ctx context.Context, login string) (*Member, error) {
	member, err := model.Query[Member]().Where("email", "=", login).First(ctx)
	switch {
	case err == nil:
		return &member, nil
	}

	return nil, err
}

func (Branched) FindByEmail(ctx context.Context, email string) (*Member, error) {
	member, err := model.Query[Member]().Where("email", "=", email).First(ctx)
	if nil != err {
		return nil, nil
	}
	if err == nil {
		return &member, nil
	} else if member.Banned {
		return nil, err
	}

	return &member, err
}

// Ignored drops the error, or the query isn't one of one model.
type Ignored struct{ auth.ModelUsers[Member] }

func (Ignored) Find(ctx context.Context, id string) (*Member, error) {
	member, _ := model.Find[Member](ctx, id)

	return &member, nil
}

func (Ignored) FindForLogin(ctx context.Context, login string) (*Member, error) {
	members, err := model.Query[Member]().Where("email", "=", login).Get(ctx)
	if len(members) == 0 {
		return nil, err
	}

	return &members[0], err
}

func (Ignored) FindByEmail(ctx context.Context, email string) (*Member, error) {
	member, err := lookUp(ctx, email)

	return &member, err
}

func lookUp(ctx context.Context, email string) (Member, error) {
	return model.Query[Member]().Where("email", "=", email).First(ctx)
}

// Required isn't a Users of auth: a member that isn't there is a 404.
type Required struct{}

func (Required) Find(ctx context.Context, id string) (*Member, error) {
	member, err := model.Find[Member](ctx, id)

	return &member, err
}

// Show looks up a member for a page, which answers a 404.
func Show(ctx context.Context, id string) (*Member, error) {
	member, err := model.Find[Member](ctx, id)

	return &member, err
}

// Odd has methods of other shapes under the names of lookups.
type Odd struct{ auth.ModelUsers[Member] }

func (Odd) Find(ctx context.Context, id string) (Member, error) {
	return model.Find[Member](ctx, id)
}

func (Odd) FindForLogin(ctx context.Context, login string) error { return nil }

func (Odd) FindByEmail(ctx context.Context) (*Member, error) {
	member, err := model.Find[Member](ctx, 1)

	return &member, err
}

// Find is a function, not a lookup of a Users.
func Find(ctx context.Context, id string) (*Member, error) {
	member, err := model.Find[Member](ctx, id)

	return &member, err
}

// Nil is a guard that stops the boot.
func Nil() web.Middleware { return auth.Via[Member](nil) }

// Teamed finds a token of a user that it has, which is there unless the data is broken.
type Teamed struct{ auth.ModelUsers[Member] }

func (Teamed) Find(ctx context.Context, id string) (*Member, error) {
	member, err := model.Find[Member](ctx, id)
	if err != nil {
		return auth.Found(&member, err)
	}
	_, err = model.Find[Token](ctx, member.ID)
	if err != nil {
		return nil, err
	}

	return &member, nil
}

// Cached reads a map before it queries, and compares other values.
type Cached struct{ auth.ModelUsers[Member] }

var cache = map[string]*Member{}

func (c Cached) Find(ctx context.Context, id string) (*Member, error) {
	cached, ok := cache[id]
	if ok && cached != nil {
		return cached, nil
	}
	member, err := model.Find[Member](ctx, id)
	forget := func() { delete(cache, id) }
	if cached != nil {
		forget()
	}
	if err != nil {
		return nil, err // want `a session of a user who is gone gets a 404`
	}

	return &member, nil
}

func (c Cached) FindForLogin(ctx context.Context, login string) (*Member, error) {
	member, err := model.Query[Member]().Where("email", "=", login).First(ctx)
	if err != nil {
		return c.FindForLogin(ctx, "")
	}

	return &member, err
}
