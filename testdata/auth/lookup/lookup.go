// Package lookup holds the lookups of users that return a query's not-found error.
package lookup

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"path"
	"strconv"
	"strings"

	"go.laravel.com"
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

// Providers gives the Users of this package to auth. Package accounts has
// some that it doesn't give.
var Providers = []laravel.UserProvider{
	laravel.Users[Member](Users{}), laravel.Users[Member](Keyed{}), laravel.Users[Member](Recorded{}),
	laravel.Users[Member](Refusing{}), laravel.Users[Member](Advised{}), laravel.Users[Member](Masked{}),
	laravel.Users[Member](Marked{}), laravel.Users[Member](Tested{}), laravel.Users[Member](Left{}),
	laravel.Users[Member](Looped{}), laravel.Users[Member](Hidden{}), laravel.Users[Member](Result{}),
	laravel.Users[Member](Wrapping{}), laravel.Users[Member](row{}), laravel.Users[Member](Fetched{}),
	laravel.Users[Member](Asked{}), laravel.Users[Member](Empty{}), laravel.Users[Member](Kept{}),
	laravel.Users[Member](Compared{}), laravel.Users[Member](Stored{}), laravel.Users[Member](Adapted{}),
	laravel.Users[Member](Wrapped{}), laravel.Users[Member](Deferred{}), laravel.Users[Member](Branched{}),
	laravel.Users[Member](Ignored{}), laravel.Users[Member](Teamed{}), laravel.Users[Member](&Cached{}),
	laravel.Users[Member](struct{ Based }{}),
}

// Based is embedded in the type that auth is given.
type Based struct{ auth.ModelUsers[Member] }

func (Based) Find(ctx context.Context, id string) (*Member, error) {
	member, err := model.Find[Member](ctx, id)

	return &member, err // want `a session of a user who is gone gets a 404`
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

// Guard reads a token, and then its member, who may be gone. The query of the token has no
// report, since the guard may mean its 404.
func Guard(r *web.Request) (*Member, error) {
	token, err := model.Query[Token]().Where("secret", "=", r.BearerToken()).First(r.Context())
	if err != nil {
		return nil, err
	}
	member, err := model.Find[Member](r.Context(), token.ID)

	return &member, err // want `a request that no user matches gets a 404, not a 401 or a guest's page, since this guard of auth.Via returns the query's not-found error: return auth.Found\(&member, err\)`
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

// Refusing gives nil and the error of the query for a banned member too, whose error is
// nil. auth.Found would log that member in.
type Refusing struct{ auth.ModelUsers[Member] }

func (Refusing) Find(ctx context.Context, id string) (*Member, error) {
	member, err := model.Find[Member](ctx, id)
	if err == nil {
		if !member.Banned {
			return &member, nil
		}
	}

	return nil, err // want `since Find returns the query's not-found error: return nil, nil where errors.Is\(err, sql.ErrNoRows\)`
}

func (Refusing) FindForLogin(ctx context.Context, login string) (*Member, error) {
	member, err := model.Query[Member]().Where("email", "=", login).First(ctx)
	if err != nil {
		return nil, err // want `since FindForLogin returns the query's not-found error: return auth.Found\(&member, err\)`
	}
	if member.Banned {
		return nil, err
	}

	return &member, nil
}

func (Refusing) FindByEmail(ctx context.Context, email string) (*Member, error) {
	member, err := model.Query[Member]().Where("email", "=", email).First(ctx)
	if err == nil {
		if member.Banned {
			return nil, err
		}

		return &member, nil
	}

	return nil, err // want `since FindByEmail returns the query's not-found error: return auth.Found\(&member, err\)`
}

// Advised is Refusing with the change that each report asks for.
type Advised struct{ auth.ModelUsers[Member] }

func (Advised) Find(ctx context.Context, id string) (*Member, error) {
	member, err := model.Find[Member](ctx, id)
	if err == nil {
		if !member.Banned {
			return &member, nil
		}
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	return nil, err
}

func (Advised) FindForLogin(ctx context.Context, login string) (*Member, error) {
	member, err := model.Query[Member]().Where("email", "=", login).First(ctx)
	if err != nil {
		return auth.Found(&member, err)
	}
	if member.Banned {
		return nil, err
	}

	return &member, nil
}

func (Advised) FindByEmail(ctx context.Context, email string) (*Member, error) {
	member, err := model.Query[Member]().Where("email", "=", email).First(ctx)
	if err == nil {
		if member.Banned {
			return nil, err
		}

		return &member, nil
	}

	return auth.Found(&member, err)
}

// Masked changes the member that it gives, which auth.Found wouldn't.
type Masked struct{ auth.ModelUsers[Member] }

func masked(member *Member) *Member {
	member.Password = ""

	return member
}

func (Masked) Find(ctx context.Context, id string) (*Member, error) {
	member, err := model.Find[Member](ctx, id)

	return masked(&member), err // want `since Find returns the query's not-found error: return nil, nil where errors.Is\(err, sql.ErrNoRows\)`
}

func (Masked) FindForLogin(ctx context.Context, login string) (*Member, error) {
	member, err := model.Query[Member]().Where("email", "=", login).First(ctx)
	if err == nil {
		return masked(&member), nil
	} else {
		return nil, err // want `since FindForLogin returns the query's not-found error: return nil, nil where errors.Is\(err, sql.ErrNoRows\)`
	}
}

// The lookups below have no report.

func (Masked) FindByEmail(ctx context.Context, email string) (*Member, error) {
	member, err := model.Query[Member]().Where("email", "=", email).First(ctx)
	if err == nil {
		_ = member
	}

	return nil, err // want `since FindByEmail returns the query's not-found error: return nil, nil where errors.Is\(err, sql.ErrNoRows\)`
}

// Marked changes the member that it gives beside the error.
type Marked struct{ auth.ModelUsers[Member] }

func (Marked) Find(ctx context.Context, id string) (*Member, error) {
	member, err := model.Find[Member](ctx, id)
	if err != nil {
		return masked(&member), err // want `since Find returns the query's not-found error: return nil, nil where errors.Is\(err, sql.ErrNoRows\)`
	}

	return &member, nil
}

// Tested finds that no member matches by the member that the query gives then.
type Tested struct{ auth.ModelUsers[Member] }

func (Tested) Find(ctx context.Context, id string) (*Member, error) {
	member, err := model.Find[Member](ctx, id)
	if member.ID == 0 {
		return nil, nil
	}

	return &member, err
}

func (Tested) FindForLogin(ctx context.Context, login string) (*Member, error) {
	member, err := model.Query[Member]().Where("email", "=", login).First(ctx)
	if err != nil {
		if member.ID == 0 {
			return nil, nil
		}

		return nil, err
	}

	return &member, nil
}

func (Tested) FindByEmail(ctx context.Context, email string) (*Member, error) {
	member, err := model.Query[Member]().Where("email", "=", email).First(ctx)
	switch member.ID {
	case 0:
		return nil, nil
	}

	return &member, err
}

// Left stops before it gives the error, for a member who isn't there or an empty login.
type Left struct{ auth.ModelUsers[Member] }

func (Left) Find(ctx context.Context, id string) (*Member, error) {
	member, err := model.Find[Member](ctx, id)
	mustExist(&member)

	return &member, err
}

func (Left) FindForLogin(ctx context.Context, login string) (*Member, error) {
	member, err := model.Query[Member]().Where("email", "=", login).First(ctx)
	if login == "nobody@example.com" {
		return nil, nil
	}

	return &member, err
}

func mustExist(member *Member) {
	if member.ID == 0 {
		panic(auth.ErrUnauthenticated)
	}
}

// Looped gives a member that no query wrote when it has no column to ask for.
type Looped struct{ auth.ModelUsers[Member] }

func (Looped) FindForLogin(ctx context.Context, login string) (*Member, error) {
	var member Member
	var err error
	for _, column := range columns {
		member, err = model.Query[Member]().Where(column, "=", login).First(ctx)
		if err == nil {
			break
		}
	}

	return &member, err
}

var columns []string

// Hidden changes the error through a function or a pointer that it makes before the query.
type Hidden struct{ auth.ModelUsers[Member] }

func (Hidden) Find(ctx context.Context, id string) (*Member, error) {
	var member Member
	var err error
	forgive := func() {
		if errors.Is(err, sql.ErrNoRows) {
			err = nil
		}
	}
	member, err = model.Find[Member](ctx, id)
	forgive()
	if err == nil {
		return nil, nil
	}

	return &member, err
}

func (Hidden) FindForLogin(ctx context.Context, login string) (*Member, error) {
	var member Member
	var err error
	failure := &err
	member, err = model.Query[Member]().Where("email", "=", login).First(ctx)
	*failure = hide(*failure)
	if err == nil {
		return nil, nil
	}

	return &member, err
}

func (Hidden) FindByEmail(ctx context.Context, email string) (*Member, error) {
	var member Member
	member, failure = model.Query[Member]().Where("email", "=", email).First(ctx)
	forget()

	return found(member), failure
}

var failure error

func forget() { failure = hide(failure) }

func found(member Member) *Member {
	if member.ID == 0 {
		return nil
	}

	return &member
}

// Result writes the error to a result that has a name.
type Result struct{ auth.ModelUsers[Member] }

func (Result) Find(ctx context.Context, id string) (_ *Member, err error) {
	member, err := model.Find[Member](ctx, id)

	return &member, err // want `since Find returns the query's not-found error: return auth.Found\(&member, err\)`
}

// A row gives the error as it is, and isn't given to auth: Wrapping passes it to
// auth.Found.
type row struct{ auth.ModelUsers[Member] }

func (row) Find(ctx context.Context, id string) (*Member, error) {
	member, err := model.Find[Member](ctx, id)

	return &member, err
}

// Wrapping adapts a row.
type Wrapping struct{ row }

func (w Wrapping) Find(ctx context.Context, id string) (*Member, error) {
	return auth.Found(w.row.Find(ctx, id))
}

// Fetched knows that the member is there before it looks the member up.
type Fetched struct{ auth.ModelUsers[Member] }

func (Fetched) Find(ctx context.Context, id string) (*Member, error) {
	if !known(ctx, id) {
		return nil, nil
	}
	member, err := model.Find[Member](ctx, id)

	return &member, err
}

// Asked asks for the member in a function literal first.
type Asked struct{ auth.ModelUsers[Member] }

func (Asked) Find(ctx context.Context, id string) (*Member, error) {
	exists := func() bool { return known(ctx, id) }
	if !exists() {
		return nil, nil
	}
	member, err := model.Find[Member](ctx, id)

	return &member, err
}

func known(ctx context.Context, id string) bool {
	exists, err := model.Query[Member]().Where("id", "=", id).Exists(ctx)

	return err == nil && exists
}

func (Fetched) FindForLogin(ctx context.Context, login string) (*Member, error) {
	token, err := model.Query[Token]().Where("secret", "=", login).First(ctx)
	if err != nil {
		return nil, nil
	}
	member, err := model.Find[Member](ctx, token.ID)

	return &member, err
}

func (Fetched) FindByEmail(ctx context.Context, email string) (*Member, error) {
	members, err := model.Query[Member]().Where("email", "=", email).Get(ctx)
	if err != nil || len(members) == 0 {
		return nil, err
	}
	member, err := model.Find[Member](ctx, members[0].ID)

	return &member, err
}

// Empty has a branch for the member that does nothing.
type Empty struct{ auth.ModelUsers[Member] }

func (Empty) Find(ctx context.Context, id string) (*Member, error) {
	member, err := model.Find[Member](ctx, id)
	if err == nil {
	}

	return &member, err // want `since Find returns the query's not-found error: return auth.Found\(&member, err\)`
}

// Host is a guard that means the 404 of a host without a tenant.
func Host(r *web.Request) (*Member, error) {
	_, err := model.Query[Token]().Where("secret", "=", r.Host).First(r.Context())
	if err != nil {
		return nil, err
	}
	member, err := model.Query[Member]().First(r.Context())

	return auth.Found(&member, err)
}

// Listed is a guard whose query gives no error for no rows.
func Listed(r *web.Request) (*Member, error) {
	members, err := model.Query[Member]().Where("email", "=", r.BearerToken()).Get(r.Context())
	if err != nil {
		return nil, err
	}
	if len(members) == 0 {
		return nil, nil
	}

	return &members[0], nil
}

// Refetched is a guard that finds the member twice.
func Refetched(r *web.Request) (*Member, error) {
	first, err := model.Query[Member]().First(r.Context())
	if err != nil {
		return auth.Found(&first, err)
	}
	second, err := model.Find[Member](r.Context(), first.ID)

	return &second, err
}

// Named is a guard of a route that names its member, whose 404 is meant.
func Named(r *web.Request) (*Member, error) {
	member, err := model.Query[Member]().FromRoute(r, "member")

	return &member, err
}

// Nested finds the token of the route in the query of the member.
func Nested(r *web.Request) (*Member, error) {
	member, err := model.Find[Member](r.Context(), must(model.FromRoute[Token](r, "token")).ID)

	return &member, err
}

func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}

	return value
}

// Pathed reads the member's key out of the path.
func Pathed(r *web.Request) (*Member, error) {
	member, err := model.Find[Member](r.Context(), r.PathValue("member"))

	return &member, err
}

// PathedLater reads it with the method value of a request in parentheses.
func PathedLater(r *web.Request) (*Member, error) {
	read := (r.Request).PathValue
	member, err := model.Find[Member](r, read("member"))

	return &member, err
}

// Helped lets a function find the key, which may read it out of the path. This one doesn't,
// but the analyzer doesn't look.
func Helped(r *web.Request) (*Member, error) {
	member, err := model.Find[Member](r.Context(), bearer(r))

	return &member, err
}

func bearer(r *web.Request) string { return r.BearerToken() }

// Read lets a function value find the key.
func Read(r *web.Request) (*Member, error) {
	member, err := model.Find[Member](r.Context(), key(r))

	return &member, err
}

var key = bearer

// Held keeps the request in a struct, whose method may read the path.
func Held(r *web.Request) (*Member, error) {
	member, err := model.Find[Member](r.Context(), holder{r}.key())

	return &member, err
}

type holder struct{ r *web.Request }

func (h holder) key() string { return h.r.PathValue("member") }

// Trimmed reads the path itself.
func Trimmed(r *web.Request) (*Member, error) {
	member, err := model.Find[Member](r.Context(), strings.TrimPrefix(r.URL.Path, "/members/"))

	return &member, err
}

// Located gives the URL to a function.
func Located(r *web.Request) (*Member, error) {
	member, err := model.Find[Member](r.Context(), last(r.URL))

	return &member, err
}

func last(u *url.URL) string { return path.Base(u.Path) }

// Contextual gives the request's context to a function, which may read the route that a
// middleware keeps there, in an argument of the query.
func Contextual(r *web.Request) (*Member, error) {
	member, err := model.Query[Member]().Where("email", "=", param(r.Context())).First(r.Context())

	return &member, err
}

func param(ctx context.Context) string {
	value, _ := ctx.Value(memberKey{}).(string)

	return value
}

type memberKey struct{}

// ContextualLater does so with a variable of the context.
func ContextualLater(r *web.Request) (*Member, error) {
	ctx := r.Context()
	member, err := model.Find[Member](ctx, param(ctx))

	return &member, err
}

// Scoped keeps the context in a variable that another function may read.
func Scoped(r *web.Request) (*Member, error) {
	scope = r.Context()
	member, err := model.Find[Member](r, scoped())

	return &member, err
}

var scope context.Context

func scoped() string { return param(scope) }

// Valued reads what a middleware keeps in the context itself.
func Valued(r *web.Request) (*Member, error) {
	member, err := model.Find[Member](r.Context(), r.Value(memberKey{}))

	return &member, err
}

// ValuedLater reads it of the context.
func ValuedLater(r *web.Request) (*Member, error) {
	member, err := model.Find[Member](r.Context(), r.Context().Value(memberKey{}))

	return &member, err
}

// Renamed keeps the request in another variable.
func Renamed(r *web.Request) (*Member, error) {
	request := r
	member, err := model.Find[Member](request.Context(), request.BearerToken())

	return &member, err
}

// Domain finds the member of a route's domain, such as {account}.example.com.
func Domain(r *web.Request) (*Member, error) {
	member, err := model.Query[Member]().Where("email", "=", account(r.Host)).First(r.Context())

	return &member, err
}

func account(host string) string {
	name, _, _ := strings.Cut(strings.TrimPrefix(host, "http://"), ".")

	return name + "@example.com"
}

// DomainName reads the host without its port.
func DomainName(r *web.Request) (*Member, error) {
	member, err := model.Query[Member]().Where("email", "=", account(r.Hostname())).First(r.Context())

	return &member, err
}

// DomainRoot reads the host with its scheme.
func DomainRoot(r *web.Request) (*Member, error) {
	member, err := model.Query[Member]().Where("email", "=", account(r.Root())).First(r.Context())

	return &member, err
}

// Shortened keeps the context in a variable that only the query is given.
func Shortened(r *web.Request) (*Member, error) {
	ctx := r.Context()
	member, err := model.Find[Member](ctx, r.BearerToken())

	return &member, err // want `this guard of auth.Via returns the query's not-found error`
}

// Queried reads a token of the query, which is no part of the route.
func Queried(r *web.Request) (*Member, error) {
	member, err := model.Find[Member](r.Context(), r.URL.Query().Get("token"))

	return &member, err // want `this guard of auth.Via returns the query's not-found error`
}

// Ref is another name for the pointer to a member.
type Ref = *Member

// Aliased is a guard whose result has another name.
func Aliased(r *web.Request) (Ref, error) {
	member, err := model.Find[Member](r.Context(), r.BearerToken())

	return &member, err // want `this guard of auth.Via returns the query's not-found error`
}

// Reported gives the guards above that have a report to auth.
func Reported() []web.Middleware {
	return []web.Middleware{auth.Via(Aliased), auth.Via(Queried), auth.Via(Shortened)}
}

// Silent gives the guards without a report to auth.
func Silent() []web.Middleware {
	return []web.Middleware{
		auth.Via(Host), auth.Via(Listed), auth.Via(Refetched), auth.Via(Named), auth.Via(Nested), auth.Via(Pathed), auth.Via(PathedLater),
		auth.Via(Helped), auth.Via(Read), auth.Via(Held), auth.Via(Trimmed), auth.Via(Located),
		auth.Via(Contextual), auth.Via(ContextualLater), auth.Via(Scoped), auth.Via(Valued), auth.Via(ValuedLater), auth.Via(Renamed),
		auth.Via(Domain), auth.Via(DomainName), auth.Via(DomainRoot),
	}
}

// Kept writes the error to a field.
type Kept struct{ auth.ModelUsers[Member] }

func (Kept) Find(ctx context.Context, id string) (*Member, error) {
	var state struct{ err error }
	member, err := Member{}, error(nil)
	member, state.err = model.Find[Member](ctx, id)
	if state.err != nil {
		return nil, nil
	}

	return &member, err
}

func (Kept) FindForLogin(ctx context.Context, login string) (*Member, error) {
	member, err := model.Query[Member]().Where("email", "=", login).First(ctx)
	if err == nil {
		return &member, nil
	} else if login != "" {
		return nil, nil
	}

	return nil, err
}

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
