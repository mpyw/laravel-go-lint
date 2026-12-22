package column

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"

	"example.com/app/model/models"
)

// Login finds the user of a login by the login's name, for whichever user
// type its caller gives.
func Login[U auth.Authenticatable](ctx context.Context) {
	auth.ModelUsers[U]{Username: "login"}.FindForLogin(ctx, "a")
}

// Decorated holds any provider, and finds the user of a login with it.
type Decorated struct{ auth.Users[Member] }

// Keyless is a user type without an ID, which the framework can't read.
type Keyless struct {
	Member `db:"-"`
	Name   string
}

// Joined is a Member with its join row, which a query can't read.
type Joined struct {
	Member
	Join models.Membership `model:"join"`
}

// Tagged is a generic user type.
type Tagged[T any] struct {
	ID    int64
	Email string
	Tag   T
}

func (Tagged[T]) AuthIdentifier() string    { return "" }
func (Tagged[T]) AuthPassword() string      { return "" }
func (Tagged[T]) AuthRememberToken() string { return "" }

// NewUsers returns the users of an application. Its caller may give them
// to a type that finds logins itself.
func NewUsers() auth.Users[Member] { return auth.ModelUsers[Member]{Username: "login"} }

// Unsure are the cases that the analyzer is silent on, since it can't
// tell what the framework does, or the panic isn't about Username. The
// oracle doesn't run them: the framework panics on most.
var Unsure = []func(){
	// The value may change before a login, or a login may never read it.
	func() {
		users := auth.ModelUsers[Member]{Username: "login"}
		users.Username = "handle"
		users.FindForLogin(ctx, "a")
	},
	func() {
		users := auth.ModelUsers[Member]{}
		users.Username = "login"
		_ = laravel.Users[Member](users)
	},
	func() { _ = Active{auth.ModelUsers[Member]{Username: "login"}} },
	func() { _ = laravel.Users(NewUsers()) },
	func() { auth.ModelUsers[Member].FindForLogin(auth.ModelUsers[Member]{Username: "login"}, ctx, "a") },
	func() { _ = laravel.Users[Member](Accounts{ModelUsers: struct{ Username string }{"login"}}) },
	func() { _ = laravel.Users[Member](Decorated{auth.ModelUsers[Member]{Username: "login"}}) },
	// The framework panics on the user type before it reads Username.
	func() { auth.ModelUsers[Keyless]{Username: "login"}.FindForLogin(ctx, "a") },
	func() { auth.ModelUsers[Joined]{Username: "login"}.FindForLogin(ctx, "a") },
	// The analyzers don't read a generic model.
	func() { auth.ModelUsers[Tagged[int]]{Username: "login"}.FindForLogin(ctx, "a") },
	// Session uses Username as a column only when Options.Users has no
	// provider for the user type.
	func() { _ = auth.Session[Member]{Username: "login"} },
	func() {
		_ = laravel.Options{
			Users: []laravel.UserProvider{laravel.Users[Member](Active{})},
			Middleware: func(m *laravel.Middleware, _ *config.Config) {
				m.Web.Append(auth.Session[Member]{Username: "login"})
			},
		}
	},
}
