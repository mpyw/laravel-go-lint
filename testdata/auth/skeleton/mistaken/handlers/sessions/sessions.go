// Package sessions logs users in and out.
package sessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// Login is the form of the login page.
type Login struct {
	Handle   string `json:"handle"`
	Password string `json:"password"`
}

// Rules are the form's.
func (f *Login) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Handle, rule.Required), rule.Field(&f.Password, rule.Required))
}

// Create shows the form.
func Create(*web.Request) *web.Response { return web.Text("Log in") }

// Store logs a user in.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Attempt(r, form.Handle, form.Password, false); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("home")
}

// Destroy logs the user out.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/")
}
