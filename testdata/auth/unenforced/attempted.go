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
	func(r *web.Request) *web.Response {
		password := r.FormValue("password")
		switch {
		case password == "":
			return web.Abort(422)
		case auth.Attempt(r, r.FormValue("email"), password, false) != nil:
			return web.Abort(422)
		default:
			_ = auth.ConfirmPassword(r, password)
			return done()
		}
	},
	func(r *web.Request) *web.Response {
		var err error
		if r.FormValue("remember") == "" {
			err = auth.AttemptThrottled(r, r.FormValue("email"), r.FormValue("password"), false, rate.PerMinute(3))
		} else {
			err = auth.Attempt(r, r.FormValue("email"), r.FormValue("password"), true)
		}
		if err != nil {
			return web.Fail(err)
		}
		auth.ConfirmPassword(r, r.FormValue("password"))
		return done()
	},
	func(r *web.Request) *web.Response {
		err := auth.Attempt(r, r.FormValue("email"), r.FormValue("password"), false)
		if err == nil {
			_ = auth.ConfirmPassword(r, r.FormValue("password"))
			return done()
		}
		return web.Fail(err)
	},
}

// Unattempted are the functions that log nobody in before they confirm a password.
func Unattempted(r *web.Request, password string) []func() {
	auth.ConfirmPassword(r, password) // want `^auth\.ConfirmPassword refuses nobody here, since its error is dropped: stop when its error isn't nil$`
	if err := auth.Attempt(r, "a", password, false); err != nil {
		return nil
	}
	auth.ConfirmPassword(r, password)
	auth.LogoutOtherDevices(r, password) // want `^auth\.LogoutOtherDevices refuses nobody here, since its error is dropped: stop when its error isn't nil$`

	return []func(){
		func() {
			auth.ConfirmPassword(r, password) // want `^auth\.ConfirmPassword refuses nobody here, since its error is dropped$`
		},
	}
}

// Unchecked are the functions whose login lets a wrong password go on, or runs only when
// the confirmation doesn't.
func Unchecked(r *web.Request, password string) []func() {
	return []func(){
		func() {
			_ = auth.Attempt(r, "a", password, false)
			_ = auth.ConfirmPassword(r, password) // want `^auth\.ConfirmPassword refuses nobody here, since its error is dropped$`
		},
		func() {
			switch r.FormValue("action") {
			case "login":
				if err := auth.Attempt(r, "a", password, false); err != nil {
					return
				}
			case "confirm":
				auth.ConfirmPassword(r, password) // want `^auth\.ConfirmPassword refuses nobody here, since its error is dropped$`
			}
		},
		func() {
			if r.FormValue("email") != "" {
				if err := auth.Attempt(r, "a", password, false); err != nil {
					return
				}
			} else {
				auth.ConfirmPassword(r, password) // want `^auth\.ConfirmPassword refuses nobody here, since its error is dropped$`
			}
		},
		func() {
			select {
			case <-r.Context().Done():
				if err := auth.Attempt(r, "a", password, false); err != nil {
					return
				}
			default:
				auth.ConfirmPassword(r, password) // want `^auth\.ConfirmPassword refuses nobody here, since its error is dropped$`
			}
		},
	}
}
