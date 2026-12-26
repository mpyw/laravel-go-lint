package signedin

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"example.com/app/event/token"
	"example.com/app/event/token/api"
)

// The oracle runs nothing of this file.

// A Member has the methods of a user on its pointer only. A guard for the pointer needs a
// laravel.Users of the application's own.
type Member struct{ ID int64 }

// AuthIdentifier identifies the member.
func (*Member) AuthIdentifier() string { return "1" }

// AuthPassword isn't read.
func (*Member) AuthPassword() string { return "" }

// AuthRememberToken isn't read.
func (*Member) AuthRememberToken() string { return "" }

// An Admin is a user that the package logs in as a pointer.
type Admin struct{ User }

func signIn(r *web.Request, admin *Admin) error { return auth.Login(r, &admin, false) }

// An Editor is a user whose pointers another package's guard may find.
type Editor struct{ User }

type finder interface {
	Find(ctx context.Context, id string) (**Editor, error)
	FindForLogin(ctx context.Context, login string) (**Editor, error)
	FindByEmail(ctx context.Context, email string) (**Editor, error)
	UpdatePassword(ctx context.Context, user **Editor, hash string) error
	UpdateRememberToken(ctx context.Context, user **Editor, token string) error
}

func editors(users finder) laravel.UserProvider { return laravel.Users[*Editor](users) }

// A Guest is a user whose event the package dispatches itself.
type Guest struct{ User }

func welcome(ctx context.Context, guest *Guest) error {
	return event.Dispatch(ctx, auth.LoggedIn[*Guest]{User: guest})
}

// visit logs in through a package that dispatches the events with a pointer.
var visit = api.Visit

// Holder is a name of the user of a token that differs from the one of package issue.
type Holder = token.Owner

func listen[U any]() []laravel.Listener {
	return []laravel.Listener{
		laravel.Listen(run[auth.LoggedIn[U]]),
		laravel.Listen(run[auth.LoggedIn[*U]]),
	}
}

// Unsure are listeners that may run.
var Unsure = append(listen[User](),
	laravel.Listen(run[auth.LoggedIn[*Member]]),
	laravel.Listen(run[auth.LoggedIn[*Admin]]),
	laravel.Listen(run[auth.LoggedIn[*Editor]]),
	laravel.Listen(run[auth.LoggedIn[*Guest]]),
	laravel.Listen(run[auth.LoggedIn[auth.Authenticatable]]),
	laravel.Listen(run[auth.LoggedIn[*token.Owner]]),
	laravel.Listen(run[*auth.LoggedOut[token.Owner]]),
	laravel.Listen(run[model.Updated[*token.Owner]]),
	laravel.Listen(run[auth.LoggedIn[*Holder]]),
	laravel.Listen(run[model.Updated[*Holder]]),
	laravel.Listen(run[auth.EmailVerified[*token.Owner]]),
	laravel.Listen(run[model.Created[*token.Owner]]),
	laravel.Listen(run[model.Deleted[*token.Shared[int, token.Owner]]]),
	laravel.Listen(run[auth.EmailVerified[*token.Shared[[]token.Owner, map[string]token.Owner]]]),
	laravel.Listen(run[*auth.LoggedIn[token.Owner]]),      // want `^the listener for \*auth\.LoggedIn\[token\.Owner\] never runs, since the auth package dispatches auth\.LoggedIn\[token\.Owner\]: declare the listener's event as auth\.LoggedIn\[token\.Owner\]$`
	laravel.Listen(run[auth.PasswordReset[*token.Owner]]), // want `^the listener for auth\.PasswordReset\[\*token\.Owner\] never runs, since the auth package dispatches auth\.PasswordReset\[token\.Owner\]: declare the listener's event as auth\.PasswordReset\[token\.Owner\]$`
	laravel.Listen(run[auth.TwoFactorEnabled[*User]]),     // want `^the listener for auth\.TwoFactorEnabled\[\*signedin\.User\] never runs, since the auth package dispatches auth\.TwoFactorEnabled\[signedin\.User\]: declare the listener's event as auth\.TwoFactorEnabled\[signedin\.User\]$`
	// The application dispatches this event itself.
	laravel.Listen(run[auth.Registered[*User]]),
)
