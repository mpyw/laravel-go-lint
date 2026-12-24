// Package column holds the cases of auth.ModelUsers values whose Username
// modelcolumn checks. The oracle runs each case of Logins, which finds a
// user itself, and logs in through an application with each provider of
// Providers.
package column

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/auth"

	"example.com/app/model/models"
)

// Use makes the cases of Logins run on ctx.
func Use(c context.Context) { ctx = c }

var (
	ctx = context.Background()
	// handle is a column that the analyzer can't read.
	handle = "handle"
)

const loginName = "login"

// Member is a user type that logs in by its handle.
type Member struct {
	ID      int64
	Handle  string
	Email   string
	Options string
	Address models.Address `db:",embed"`
}

func (Member) AuthIdentifier() string    { return "" }
func (Member) AuthPassword() string      { return "" }
func (Member) AuthRememberToken() string { return "" }

// Accounts embeds ModelUsers and replaces another method than
// FindForLogin, so Username still names the login's column.
type Accounts struct {
	Note string
	auth.ModelUsers[Member]
}

func (Accounts) Find(context.Context, string) (*Member, error) { return nil, nil }

// Outer reaches ModelUsers through Accounts.
type Outer struct{ Accounts }

// Pointed embeds a pointer to ModelUsers.
type Pointed struct{ *auth.ModelUsers[Member] }

// Of is Accounts for any user type.
type Of[U auth.Authenticatable] struct{ auth.ModelUsers[U] }

// Renamed has a Username of its own, which FindForLogin doesn't read.
type Renamed struct {
	auth.ModelUsers[Member]
	Username string
}

// Members is ModelUsers under another name.
type Members = auth.ModelUsers[Member]

// Active finds the user of a login itself, so its Username names whatever
// it likes.
type Active struct{ auth.ModelUsers[Member] }

func (Active) FindForLogin(context.Context, string) (*Member, error) { return nil, nil }

// Wrapped gets Active's FindForLogin.
type Wrapped struct{ Active }

// ModelUsers has the name of auth's, but its Username is its own.
type ModelUsers[U auth.Authenticatable] struct{ Username string }

func (ModelUsers[U]) Find(context.Context, string) (*U, error)              { return nil, nil }
func (ModelUsers[U]) FindForLogin(context.Context, string) (*U, error)      { return nil, nil }
func (ModelUsers[U]) FindByEmail(context.Context, string) (*U, error)       { return nil, nil }
func (ModelUsers[U]) UpdatePassword(context.Context, *U, string) error      { return nil }
func (ModelUsers[U]) UpdateRememberToken(context.Context, *U, string) error { return nil }

// Logins are the cases that each find the user of a login.
var Logins = []func(){
	func() {
		auth.ModelUsers[Member]{Username: "login"}.FindForLogin(ctx, "a") // want `Member has no column "login": its columns are id, handle, email, options, address_street, address_city`
	},
	func() {
		(&auth.ModelUsers[Member]{Username: "handel"}).FindForLogin(ctx, "a") // want `Member has no column "handel": its columns are id, handle, email, options, address_street, address_city(?<hint> \(did you mean "handle"\?\))$`
	},
	// Where's rules: a column of the model's own table, one with a path
	// into it, and an embedded struct, which a string can't fill.
	func() {
		auth.ModelUsers[Member]{Username: "members.login"}.FindForLogin(ctx, "a") // want `Member has no column "login": its columns are id, handle, email, options, address_street, address_city`
	},
	func() {
		auth.ModelUsers[Member]{Username: "settings->login"}.FindForLogin(ctx, "a") // want `Member has no column "settings": its columns are id, handle, email, options, address_street, address_city`
	},
	func() {
		auth.ModelUsers[Member]{Username: "address"}.FindForLogin(ctx, "a") // want `Member's address is a models.Address, which spans the columns address_\*, but it was given a string(?<hint> \(the string is the login: set Username to a column that holds it\))$`
	},
	func() {
		auth.ModelUsers[Member]{Username: "handle"}.FindForLogin(ctx, "a")
		auth.ModelUsers[Member]{Username: " members.handle "}.FindForLogin(ctx, "a")
		auth.ModelUsers[Member]{Username: "address_city"}.FindForLogin(ctx, "a")
		auth.ModelUsers[Member]{Username: "options->login"}.FindForLogin(ctx, "a")
		auth.ModelUsers[Member]{Username: "profiles.login"}.FindForLogin(ctx, "a")
		auth.ModelUsers[Member]{Username: handle}.FindForLogin(ctx, "a")
	},
	// No Username, or an empty one, is email, which Member has.
	func() {
		auth.ModelUsers[Member]{}.FindForLogin(ctx, "a")
		auth.ModelUsers[Member]{Username: ""}.FindForLogin(ctx, "a")
		Accounts{}.FindForLogin(ctx, "a")
	},
	// ModelUsers's other methods don't read Username.
	func() {
		auth.ModelUsers[Member]{Username: "login"}.Find(ctx, "1")
		auth.ModelUsers[Member]{Username: "login"}.FindByEmail(ctx, "a")
	},
}

// Providers are the cases that each give an application the users it logs
// in.
var Providers = []func() laravel.UserProvider{
	func() laravel.UserProvider {
		return laravel.Users[Member](auth.ModelUsers[Member]{Username: "login"}) // want `Member has no column "login": its columns are id, handle, email, options, address_street, address_city`
	},
	func() laravel.UserProvider {
		return laravel.Users((&auth.ModelUsers[Member]{loginName})) // want `Member has no column "login": its columns are id, handle, email, options, address_street, address_city`
	},
	func() laravel.UserProvider {
		return laravel.Users[Member](Members{Username: ("login")}) // want `Member has no column "login": its columns are id, handle, email, options, address_street, address_city`
	},
	func() laravel.UserProvider {
		return laravel.Users[Member](Accounts{Note: "a", ModelUsers: auth.ModelUsers[Member]{Username: "login"}}) // want `Member has no column "login": its columns are id, handle, email, options, address_street, address_city`
	},
	func() laravel.UserProvider {
		return laravel.Users[Member](Accounts{"a", Members{"login"}}) // want `Member has no column "login": its columns are id, handle, email, options, address_street, address_city`
	},
	// A key can name a field that the struct promotes.
	func() laravel.UserProvider {
		return laravel.Users[Member](&Accounts{Username: "login"}) // want `Member has no column "login": its columns are id, handle, email, options, address_street, address_city`
	},
	func() laravel.UserProvider {
		return laravel.Users[Member](Outer{ModelUsers: Members{Username: "login"}}) // want `Member has no column "login": its columns are id, handle, email, options, address_street, address_city`
	},
	func() laravel.UserProvider {
		return laravel.Users[Member](Outer{Accounts{Username: "login"}}) // want `Member has no column "login": its columns are id, handle, email, options, address_street, address_city`
	},
	func() laravel.UserProvider {
		return laravel.Users[Member](Pointed{&auth.ModelUsers[Member]{Username: "login"}}) // want `Member has no column "login": its columns are id, handle, email, options, address_street, address_city`
	},
	func() laravel.UserProvider {
		return laravel.Users[Member](Of[Member]{Username: "login"}) // want `Member has no column "login": its columns are id, handle, email, options, address_street, address_city`
	},
	func() laravel.UserProvider {
		return laravel.Users[Member](Of[Member]{ModelUsers: Members{Username: "login"}}) // want `Member has no column "login": its columns are id, handle, email, options, address_street, address_city`
	},
	func() laravel.UserProvider {
		return laravel.Users[Member](Renamed{auth.ModelUsers[Member]{Username: "login"}, "handle"}) // want `Member has no column "login": its columns are id, handle, email, options, address_street, address_city`
	},
	func() laravel.UserProvider {
		return laravel.Users[Member](auth.ModelUsers[Member]{Username: "handle"})
	},
	func() laravel.UserProvider {
		return laravel.Users[Member](Accounts{Username: "handle"})
	},
	func() laravel.UserProvider {
		return laravel.Users[Member](Renamed{Username: "login"})
	},
	// The FindForLogin that the framework calls isn't ModelUsers's.
	func() laravel.UserProvider {
		return laravel.Users[Member](Active{auth.ModelUsers[Member]{Username: "login"}})
	},
	func() laravel.UserProvider {
		return laravel.Users[Member](Wrapped{Username: "login"})
	},
	func() laravel.UserProvider {
		return laravel.Users[Member](ModelUsers[Member]{Username: "login"})
	},
}
