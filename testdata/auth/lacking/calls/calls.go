// Package calls has handlers whose calls of auth need personal access tokens, or a session.
package calls

import (
	"go.laravel.com/auth"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"example.com/app/auth/guards/people"
)

func done(err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}

	return web.Text("done")
}

// Issue gives the user a token.
func Issue(r *web.Request) *web.Response {
	token, err := auth.CreateToken(r, &people.User{ID: 1}, "phone")
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(token.PlainText())
}

// List counts the tokens of the user.
func List(r *web.Request) *web.Response {
	_, err := auth.Tokens(r, &people.User{ID: 1})

	return done(err)
}

// IssueAdmin gives an admin a token.
func IssueAdmin(r *web.Request) *web.Response {
	token, err := auth.CreateToken(r, &people.Admin{ID: 1}, "phone")
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(token.PlainText())
}

// ListAdmin reads the tokens of an admin.
func ListAdmin(r *web.Request) *web.Response {
	_, err := auth.Tokens(r, &people.Admin{ID: 1})

	return done(err)
}

// FindAdmin finds one of them.
func FindAdmin(r *web.Request) *web.Response {
	_, err := auth.FindToken(r, &people.Admin{ID: 1}, 1)

	return done(err)
}

// RevokeAdmin deletes them.
func RevokeAdmin(r *web.Request) *web.Response {
	_, err := auth.RevokeAllTokens(r, &people.Admin{ID: 1})

	return done(err)
}

// SignIn logs in with a password.
func SignIn(r *web.Request) *web.Response {
	return done(auth.Attempt(r, r.FormValue("email"), "secret", false))
}

// SignInSlowly does too, with a limit of its own.
func SignInSlowly(r *web.Request) *web.Response {
	return done(auth.AttemptThrottled(r, r.FormValue("email"), "secret", false, rate.PerMinute(5)))
}

// Enter logs a user in.
func Enter(r *web.Request) *web.Response {
	return done(auth.Login(r, &people.User{ID: 1}, false))
}

// EnterSafely does too, and asks for a second factor.
func EnterSafely(r *web.Request) *web.Response {
	return done(auth.LoginWithTwoFactor(r, &people.User{ID: 1}, false))
}

// SignOut logs the user out.
func SignOut(r *web.Request) *web.Response { return done(auth.Logout(r)) }

// Confirm checks the password again.
func Confirm(r *web.Request) *web.Response { return done(auth.ConfirmPassword(r, "secret")) }

// Page needs nothing.
func Page(*web.Request) *web.Response { return web.Text("done") }
