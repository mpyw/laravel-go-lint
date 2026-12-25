// Package signedin holds the cases of the listeners for the events of the auth package on a
// user.
package signedin

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/auth"
)

// A User is who logs in.
type User struct{ ID int64 }

// AuthIdentifier identifies the user.
func (User) AuthIdentifier() string { return "1" }

// AuthPassword isn't read.
func (User) AuthPassword() string { return "" }

// AuthRememberToken isn't read.
func (User) AuthRememberToken() string { return "" }

// The package logs in a User, and no pointer to one.
var _ = auth.Session[User]{}

// A Team is no user.
type Team struct{ ID int64 }

// LoggedIn is another name of the event.
type LoggedIn = auth.LoggedIn[User]

// Runs counts the events that a listener got.
var Runs int

func run[E any](context.Context, E) error {
	Runs++

	return nil
}

func greet(ctx context.Context, e auth.LoggedIn[*User]) error { return run(ctx, e) }

// Listeners each give a listener. The oracle logs a User in and out on an application with
// it.
var Listeners = []func() laravel.Listener{
	func() laravel.Listener {
		return laravel.Listen(greet) // want `^the listener for auth\.LoggedIn\[\*signedin\.User\] never runs, since the auth package dispatches auth\.LoggedIn\[signedin\.User\]: declare the listener's event as auth\.LoggedIn\[signedin\.User\]$`
	},
	func() laravel.Listener {
		return laravel.ListenAtDispatch(run[auth.UserAuthenticated[**User]]) // want `^the listener for auth\.UserAuthenticated\[\*\*signedin\.User\] never runs, since the auth package dispatches auth\.UserAuthenticated\[signedin\.User\]: declare the listener's event as auth\.UserAuthenticated\[signedin\.User\]$`
	},
	func() laravel.Listener {
		return laravel.Listen(run[*LoggedIn]) // want `^the listener for \*signedin\.LoggedIn never runs, since the auth package dispatches auth\.LoggedIn\[signedin\.User\]: declare the listener's event as auth\.LoggedIn\[signedin\.User\]$`
	},
	func() laravel.Listener {
		return laravel.Listen(run[auth.LoggedIn[any]]) // want `^the listener for auth\.LoggedIn\[any\] never runs, since the auth package dispatches it only for a user type that implements auth\.Authenticatable: declare the listener's event with the type that auth\.Session logs in, such as auth\.LoggedIn\[models\.User\]$`
	},
	func() laravel.Listener {
		return laravel.Listen(run[auth.CurrentDeviceLoggedOut[Team]]) // want `^the listener for auth\.CurrentDeviceLoggedOut\[signedin\.Team\] never runs, since the auth package dispatches it only for a user type that implements auth\.Authenticatable: declare the listener's event with the type that auth\.Session logs in, such as auth\.CurrentDeviceLoggedOut\[models\.User\]$`
	},
	func() laravel.Listener { return laravel.Listen(run[LoggedIn]) },
	func() laravel.Listener { return laravel.Listen(run[auth.UserAuthenticated[User]]) },
	func() laravel.Listener { return laravel.Listen(run[auth.CurrentDeviceLoggedOut[User]]) },
}
