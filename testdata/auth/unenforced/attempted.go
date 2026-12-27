package unenforced

import (
	"go.laravel.com/auth"
	"go.laravel.com/rate"
	"go.laravel.com/web"
)

// Attempted are the handlers that log a user in, and then confirm the password that let the
// user in. The oracle gives each the right password, and a wrong one.
var Attempted = []Handler{
	func(r *web.Request) *web.Response {
		if err := auth.Attempt(r, r.FormValue("email"), r.FormValue("password"), false); err != nil {
			return web.Fail(err)
		}
		_ = auth.ConfirmPassword(r, r.FormValue("password"))
		return done()
	},
	func(r *web.Request) *web.Response {
		password := r.FormValue("password")
		err := auth.AttemptThrottled(r, r.FormValue("email"), password, false, rate.PerMinute(3))
		if err != nil {
			return web.Fail(err)
		}
		auth.ConfirmPassword(r, password)
		return done()
	},
}

// Unattempted are the functions that log nobody in before they confirm a password.
func Unattempted(r *web.Request, password string) []func() {
	auth.ConfirmPassword(r, password) // want `^auth\.ConfirmPassword refuses nobody here, since its error is dropped: stop when its error isn't nil$`
	if err := auth.Attempt(r, "a", password, false); err != nil {
		return nil
	}
	auth.LogoutOtherDevices(r, password) // want `^auth\.LogoutOtherDevices refuses nobody here, since its error is dropped: stop when its error isn't nil$`

	return []func(){
		func() {
			auth.ConfirmPassword(r, password) // want `^auth\.ConfirmPassword refuses nobody here, since its error is dropped$`
		},
	}
}
