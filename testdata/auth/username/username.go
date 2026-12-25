// Package username holds the Usernames of auth.Session that no provider looks up.
package username

import (
	"context"
	"strconv"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/web"
)

// A Member is a user that logs in by email, or by handle.
type Member struct {
	ID       int64
	Email    string
	Handle   string
	Password string
}

func (m Member) AuthIdentifier() string  { return strconv.FormatInt(m.ID, 10) }
func (m Member) AuthPassword() string    { return m.Password }
func (Member) AuthRememberToken() string { return "" }

// Accounts looks up as ModelUsers does.
type Accounts struct {
	auth.ModelUsers[Member]
	Note string
}

// A Case gives an application's provider of a user type, and its session.
type Case = func() (laravel.UserProvider, web.Middleware)

const handle = "handle"

// Members embeds ModelUsers in a provider of its own.
func Members() (laravel.UserProvider, web.Middleware) {
	return laravel.Users[Member](Accounts{Note: "x"}),
		auth.Session[Member]{Username: "handle"} // want `a login of username.Member is looked up by email, not handle, since laravel.Users gives it a username.Accounts whose auth.ModelUsers has no Username: set Username: "handle" on that ModelUsers`
}

// Clerks gives ModelUsers itself.
func Clerks() (laravel.UserProvider, web.Middleware) {
	return laravel.Users[Clerk](auth.ModelUsers[Clerk]{}),
		auth.Session[Clerk]{Username: handle} // want `a login of username.Clerk is looked up by email, not handle, since laravel.Users gives it an auth.ModelUsers without a Username: set Username: "handle" on that ModelUsers`
}

// Officers gives the address of a ModelUsers.
func Officers() (laravel.UserProvider, web.Middleware) {
	return laravel.Users[Officer](&auth.ModelUsers[Officer]{}),
		auth.Session[Officer]{Username: "handle"} // want `since laravel.Users gives it an auth.ModelUsers without a Username`
}

// Cooks writes the ModelUsers that it embeds, with nothing in it.
func Cooks() (laravel.UserProvider, web.Middleware) {
	return laravel.Users[Cook](&Embedding{ModelUsers: auth.ModelUsers[Cook]{}}),
		auth.Session[Cook]{Username: "handle"} // want `since laravel.Users gives it a username.Embedding whose`
}

// The providers below look the handle up.

// Auditors sets the Username of ModelUsers.
func Auditors() (laravel.UserProvider, web.Middleware) {
	return laravel.Users[Auditor](auth.ModelUsers[Auditor]{Username: "handle"}), auth.Session[Auditor]{Username: "handle"}
}

// Bakers sets that of the ModelUsers that it embeds.
func Bakers() (laravel.UserProvider, web.Middleware) {
	return laravel.Users[Baker](Named{ModelUsers: auth.ModelUsers[Baker]{Username: "handle"}}), auth.Session[Baker]{Username: "handle"}
}

// Miners sets a Username that isn't a constant.
func Miners() (laravel.UserProvider, web.Middleware) {
	chosen := "handle"

	return laravel.Users[Miner](auth.ModelUsers[Miner]{Username: chosen}), auth.Session[Miner]{Username: "handle"}
}

// The providers below can't be read.

// Porters is registered twice, in two places.
func Porters(second bool) (laravel.UserProvider, web.Middleware) {
	session := auth.Session[Porter]{Username: "handle"}
	if second {
		return laravel.Users[Porter](auth.ModelUsers[Porter]{}), session
	}

	return laravel.Users[Porter](auth.ModelUsers[Porter]{Username: "handle"}), session
}

// Waiters looks up by a FindForLogin of its own.
func Waiters() (laravel.UserProvider, web.Middleware) {
	return laravel.Users[Waiter](Finding{}), auth.Session[Waiter]{Username: "handle"}
}

// Drivers embeds the ModelUsers two structs deep.
func Drivers() (laravel.UserProvider, web.Middleware) {
	return laravel.Users[Driver](Outer{Inner: Inner{}}), auth.Session[Driver]{Username: "handle"}
}

// Pilots wraps another Users.
func Pilots() (laravel.UserProvider, web.Middleware) {
	return laravel.Users[Pilot](Wrapping{}), auth.Session[Pilot]{Username: "handle"}
}

// Sailors gives a variable.
func Sailors() (laravel.UserProvider, web.Middleware) {
	given := Plain{}

	return laravel.Users[Sailor](given), auth.Session[Sailor]{Username: "handle"}
}

// Namelesses has no email to look up, so a login panics, as modelcolumn says of a
// Username that is written.
func Namelesses() (laravel.UserProvider, web.Middleware) {
	return laravel.Users[Nameless](auth.ModelUsers[Nameless]{}), auth.Session[Nameless]{Username: "handle"}
}

// Stewards gives a provider that isn't keyed.
func Stewards() (laravel.UserProvider, web.Middleware) {
	return laravel.Users[Steward](Ordered{auth.ModelUsers[Steward]{}}), auth.Session[Steward]{Username: "handle"}
}

// Boxed is a user of a type that depends on the caller.
type Boxed[T any] struct{ Member }

func session[T any]() web.Middleware {
	return auth.Session[Boxed[T]]{Username: "handle"}
}

func provider[T any]() laravel.UserProvider {
	return laravel.Users[Boxed[T]](auth.ModelUsers[Boxed[T]]{})
}

// The sessions below have no report.
var (
	ByEmail = auth.Session[Member]{Username: "email"}
	Unset   = auth.Session[Member]{}
	Empty   = auth.Session[Member]{Username: ""}
	Field   = auth.Session[Member]{Username: "login"}
	Chosen  = auth.Session[Member]{Username: chosen}
	Timed   = auth.Session[Member]{RememberFor: 0}
	Unkeyed = auth.Session[Member]{"handle", 0}
	Another = auth.Session[Guest]{Username: "handle"}
)

var chosen string

// A Guest has no provider.
type Guest struct{ Member }

// Each type below is a user of its own, with one provider.
type (
	Clerk   struct{ Member }
	Officer struct{ Member }
	Auditor struct{ Member }
	Porter  struct{ Member }
	Cook    struct{ Member }
	Baker   struct{ Member }
	Waiter  struct{ Member }
	Driver  struct{ Member }
	Pilot   struct{ Member }
	Sailor  struct{ Member }
	Miner   struct{ Member }
	Steward struct{ Member }
)

// A Nameless has no email.
type Nameless struct {
	ID       int64
	Handle   string
	Password string
}

func (Nameless) AuthIdentifier() string    { return "1" }
func (n Nameless) AuthPassword() string    { return n.Password }
func (Nameless) AuthRememberToken() string { return "" }

// Embedding gives a ModelUsers that sets nothing.
type Embedding struct{ auth.ModelUsers[Cook] }

// Named sets the Username of its ModelUsers.
type Named struct{ auth.ModelUsers[Baker] }

// Ordered is given without keys.
type Ordered struct{ auth.ModelUsers[Steward] }

// Finding looks up by a FindForLogin of its own.
type Finding struct{ auth.ModelUsers[Waiter] }

func (Finding) FindForLogin(context.Context, string) (*Waiter, error) { return nil, nil }

// Outer embeds Inner, which embeds the ModelUsers.
type (
	Inner struct{ auth.ModelUsers[Driver] }
	Outer struct{ Inner }
)

// Wrapping holds another Users.
type Wrapping struct{ auth.Users[Pilot] }

// Plain embeds a ModelUsers that the literal gives.
type Plain struct{ auth.ModelUsers[Sailor] }
