// Package user holds the cases of reads of the logged-in user, whose type the
// authuser analyzer checks. The oracle runs each on a request without a guard, on
// one of a guest, and on one of a logged-in Member.
package user

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/broadcast"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Member is the user type that the oracle's guards log in.
type Member struct{ ID int64 }

func (Member) AuthIdentifier() string    { return "1" }
func (Member) AuthPassword() string      { return "" }
func (Member) AuthRememberToken() string { return "" }

// Team is no user type.
type Team struct{ ID int64 }

// Held is a pointer with a name, which can have no methods.
type Held *Team

// Pointed implements auth.Authenticatable only by its pointer.
type Pointed struct{ ID int64 }

func (p *Pointed) AuthIdentifier() string    { return "1" }
func (p *Pointed) AuthPassword() string      { return "" }
func (p *Pointed) AuthRememberToken() string { return "" }

// Mixed has one auth method with a pointer receiver.
type Mixed struct{ Member }

func (m *Mixed) AuthPassword() string { return "" }

// Partial lacks a method of auth.Authenticatable, and has another with a pointer
// receiver.
type Partial struct{ ID int64 }

func (p *Partial) AuthIdentifier() string { return "1" }
func (p Partial) AuthPassword() string    { return "" }

// Numbered has an auth method of another type.
type Numbered struct{ Member }

func (n Numbered) AuthIdentifier() int64 { return n.ID }

// Junior has the auth method of another type from Numbered.
type Junior struct{ Numbered }

// Generic has an auth method with a type parameter.
type Generic struct{ Member }

func (Generic) AuthIdentifier[T any]() string { return "" }

// Texted is Numbered with the method that its report asks for.
type Texted struct{ Member }

func (t Texted) AuthIdentifier() string { return strconv.FormatInt(t.ID, 10) }

// Named is an interface that lacks a method of auth.Authenticatable.
type Named interface {
	AuthIdentifier() string
	AuthPassword() string
}

// Box is generic, and no user type.
type Box[T any] struct{ Value T }

// Guest is a request that a package wraps.
type Guest struct{ *web.Request }

func manages(team *Team) auth.Ability[Team] {
	return func(_ context.Context, other *Team) error { return auth.Allow(team.ID == other.ID) }
}

func views(*Team) auth.GuestAbility[Team] {
	return func(context.Context, *Team) error { return nil }
}

// The callbacks of these cases aren't written in them, so that a want is on the case.
func pointed(context.Context, *Pointed) error { return nil }

func joinTeam(_ *web.Request, team *Team) (bool, error) { return team.ID == 1, nil }

func numbered(context.Context, *Numbered) error { return nil }

func joinPointed(*web.Request, *Pointed) (*broadcast.Member, error) { return nil, nil }

func edits(*Team) auth.Ability[Member] {
	return func(context.Context, *Member) error { return nil }
}

// Reads are the cases that each read the user of a request.
var Reads = []func(r *web.Request){
	func(r *web.Request) {
		auth.User[Team](r) // want `auth\.User\[user\.Team\] panics on every call, since no guard can log in a user of that type: read the user as the type that auth\.Session or auth\.Via logs in, or, if that is user\.Team, give it the methods of auth\.Authenticatable$`
	},
	func(r *web.Request) {
		r.User[Team]() // want `Request\.User\[user\.Team\] panics on every call, since no guard can log in a user of that type: read the user as the type that auth\.Session or auth\.Via logs in, or, if that is user\.Team, give it the methods of auth\.Authenticatable$`
	},
	// The auth methods of a user model must have value receivers.
	func(r *web.Request) {
		auth.User[Pointed](r) // want `auth\.User\[user\.Pointed\] panics on every call, since no guard can log in a user of that type: only \*user\.Pointed implements auth\.Authenticatable, so give its auth methods value receivers$`
	},
	func(r *web.Request) {
		r.User[Mixed]() // want `Request\.User\[user\.Mixed\] panics on every call, since no guard can log in a user of that type: only \*user\.Mixed implements auth\.Authenticatable, so give its auth methods value receivers$`
	},
	func(r *web.Request) {
		r.User[Partial]() // want `Request\.User\[user\.Partial\] panics on every call, since no guard can log in a user of that type: read the user as the type that auth\.Session or auth\.Via logs in, or, if that is user\.Partial, give it the method AuthRememberToken\(\) string$`
	},
	func(r *web.Request) {
		r.User[Numbered]() // want `Request\.User\[user\.Numbered\] panics on every call, since no guard can log in a user of that type: read the user as the type that auth\.Session or auth\.Via logs in, or, if that is user\.Numbered, declare its AuthIdentifier method as AuthIdentifier\(\) string$`
	},
	func(r *web.Request) {
		auth.Authorize(r, numbered) // want `auth\.Authorize\[user\.Numbered\] panics on every call, since no guard can log in a user of that type: pass an ability of the type that auth\.Session or auth\.Via logs in, and check there what this user may do, or, if that is user\.Numbered, declare its AuthIdentifier method as AuthIdentifier\(\) string$`
	},
	// The method to change is that of the type that declares it.
	func(r *web.Request) {
		r.User[Junior]() // want `Request\.User\[user\.Junior\] panics on every call, since no guard can log in a user of that type: read the user as the type that auth\.Session or auth\.Via logs in, or, if that is user\.Junior, declare the AuthIdentifier method of user\.Numbered as AuthIdentifier\(\) string$`
	},
	func(r *web.Request) {
		r.User[Generic]() // want `Request\.User\[user\.Generic\] panics on every call, since no guard can log in a user of that type: read the user as the type that auth\.Session or auth\.Via logs in, or, if that is user\.Generic, give it the methods of auth\.Authenticatable$`
	},
	// With the method, and a guard for the type, the read works.
	func(r *web.Request) {
		auth.User[Texted](auth.WithUser(r, &Texted{}))
	},
	// A guard logs in users of one type, so an interface isn't that of any user.
	func(r *web.Request) {
		auth.User[any](r) // want `auth\.User\[interface \{\}\] panics on every call, since no guard can log in a user of that type: read the user as the type that auth\.Session or auth\.Via logs in$`
	},
	func(r *web.Request) {
		auth.User[Named](r) // want `auth\.User\[user\.Named\] panics on every call, since no guard can log in a user of that type: read the user as the type that auth\.Session or auth\.Via logs in$`
	},
	// Nobody can give a type of another module a method.
	func(r *web.Request) {
		r.User[time.Time]() // want `Request\.User\[time\.Time\] panics on every call, since no guard can log in a user of that type: read the user as the type that auth\.Session or auth\.Via logs in$`
	},
	func(r *web.Request) {
		auth.User[*Team](r) // want `auth\.User\[\*user\.Team\] panics on every call, since no guard can log in a user of that type: read the user as the type that auth\.Session or auth\.Via logs in$`
	},
	func(r *web.Request) {
		auth.User[Held](r) // want `auth\.User\[user\.Held\] panics on every call, since no guard can log in a user of that type: read the user as the type that auth\.Session or auth\.Via logs in$`
	},
	// A pointer has the methods with either receiver.
	func(r *web.Request) {
		auth.User[*Partial](r) // want `auth\.User\[\*user\.Partial\] panics on every call, since no guard can log in a user of that type: read the user as the type that auth\.Session or auth\.Via logs in$`
	},
	func(r *web.Request) {
		auth.User[*Numbered](r) // want `auth\.User\[\*user\.Numbered\] panics on every call, since no guard can log in a user of that type: read the user as the type that auth\.Session or auth\.Via logs in$`
	},
	func(r *web.Request) {
		auth.User[Box[int]](r) // want `auth\.User\[user\.Box\[int\]\] panics on every call, since no guard can log in a user of that type: read the user as the type that auth\.Session or auth\.Via logs in, or, if that is user\.Box\[int\], give it the methods of auth\.Authenticatable$`
	},
	func(r *web.Request) {
		(Guest{r}).User[Team]() // want `Request\.User\[user\.Team\] panics on every call, since no guard can log in a user of that type: read the user as the type that auth\.Session or auth\.Via logs in, or, if that is user\.Team, give it the methods of auth\.Authenticatable$`
	},
	// A function that is called later is one that panics later.
	func(r *web.Request) {
		read := auth.User[Team] // want `auth\.User\[user\.Team\] panics on every call, since no guard can log in a user of that type: read the user as the type that auth\.Session or auth\.Via logs in, or, if that is user\.Team, give it the methods of auth\.Authenticatable$`
		read(r)
	},
	// An ability reads the user before it runs, also one for guests.
	func(r *web.Request) {
		auth.Authorize(r, manages(&Team{ID: 1})) // want `auth\.Authorize\[user\.Team\] panics on every call, since no guard can log in a user of that type: pass an ability of the type that auth\.Session or auth\.Via logs in, and check there what this user may do, or, if that is user\.Team, give it the methods of auth\.Authenticatable$`
	},
	func(r *web.Request) {
		auth.Can(r, manages(&Team{ID: 1})) // want `auth\.Can\[user\.Team\] panics on every call, since no guard can log in a user of that type: pass an ability of the type that auth\.Session or auth\.Via logs in, and check there what this user may do, or, if that is user\.Team, give it the methods of auth\.Authenticatable$`
	},
	func(r *web.Request) {
		auth.Can(r, views(&Team{ID: 1})) // want `auth\.Can\[user\.Team\] panics on every call, since no guard can log in a user of that type: pass an ability of the type that auth\.Session or auth\.Via logs in, and check there what this user may do, or, if that is user\.Team, give it the methods of auth\.Authenticatable$`
	},
	func(r *web.Request) {
		auth.Authorize(r, pointed) // want `auth\.Authorize\[user\.Pointed\] panics on every call, since no guard can log in a user of that type: only \*user\.Pointed implements auth\.Authenticatable, so give its auth methods value receivers$`
	},
	func(r *web.Request) {
		manages(&Team{ID: 1}).Allowed(r) // want `Allowed of an auth\.Ability\[user\.Team\] panics on every call, since no guard can log in a user of that type: use an ability of the type that auth\.Session or auth\.Via logs in, and check there what this user may do, or, if that is user\.Team, give it the methods of auth\.Authenticatable$`
	},
	func(r *web.Request) {
		views(&Team{ID: 1}).Allowed(r) // want `Allowed of an auth\.GuestAbility\[user\.Team\] panics on every call, since no guard can log in a user of that type: use an ability of the type that auth\.Session or auth\.Via logs in, and check there what this user may do, or, if that is user\.Team, give it the methods of auth\.Authenticatable$`
	},
	func(r *web.Request) {
		auth.User[Member](r)
		r.User[Member]()
		auth.Authorize(r, edits(&Team{ID: 1}))
		auth.Can(r, edits(&Team{ID: 1}))
		edits(&Team{ID: 1}).Allowed(r)
	},
	// These read no guard.
	func(r *web.Request) {
		auth.AuthorizeFor(r, &Team{ID: 1}, manages(&Team{ID: 1}))
		auth.Allows(r, &Team{ID: 1}, manages(&Team{ID: 1}))
		auth.Found(&Team{ID: 1}, nil)
	},
}

// Joined tells whether the callback of a channel for a Member has run.
var Joined bool

// Channels are the cases that each register one channel, called here.
var Channels = []func(channel *routing.Channels){
	func(channel *routing.Channels) {
		channel.Private("here", joinTeam) // want `Channels\.Private\[user\.Team\] panics on every subscription, since no guard can log in a user of that type: declare the callback's second parameter as a pointer to the type that auth\.Session or auth\.Via logs in, and check there that this user may join, or, if that is user\.Team, give it the methods of auth\.Authenticatable$`
	},
	func(channel *routing.Channels) {
		channel.Presence("here", joinPointed) // want `Channels\.Presence\[user\.Pointed\] panics on every subscription, since no guard can log in a user of that type: only \*user\.Pointed implements auth\.Authenticatable, so give its auth methods value receivers$`
	},
	func(channel *routing.Channels) {
		channel.Private("here", func(_ *web.Request, _ *Member) (bool, error) {
			Joined = true

			return false, nil
		})
	},
	func(channel *routing.Channels) {
		channel.Presence("here", func(*web.Request, *Member) (*broadcast.Member, error) {
			Joined = true

			return nil, nil
		})
	},
}
