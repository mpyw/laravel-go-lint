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

// Unchecked are the handlers whose password auth.Attempt didn't check, or whose code goes on
// when it is wrong.
func Unchecked(r, other *web.Request, attempts []error, password string) *web.Response {
	if err := auth.Attempt(r, "a", password, false); err != nil {
		return web.Fail(err)
	}
	auth.ConfirmPassword(r, "b") // want `^auth\.ConfirmPassword refuses nobody here, since its error is dropped: return web\.Fail\(err\) when its error isn't nil$`
	if err := auth.Attempt(r, "a", password, false); err != nil {
		return web.Fail(err)
	}
	auth.ConfirmPassword(other, password) // want `^auth\.ConfirmPassword refuses nobody here, since its error is dropped: return web\.Fail\(err\) when its error isn't nil$`
	if err := auth.Attempt(r, "a", password, false); err != nil {
		r.Report(err)
	}
	auth.ConfirmPassword(r, password) // want `^auth\.ConfirmPassword refuses nobody here, since its error is dropped: return web\.Fail\(err\) when its error isn't nil$`
	if err := auth.Attempt(r, "a", password, false); err == nil {
		return done()
	}
	auth.ConfirmPassword(r, password) // want `^auth\.ConfirmPassword refuses nobody here, since its error is dropped: return web\.Fail\(err\) when its error isn't nil$`
	if err := auth.Attempt(r, "a", password, false); err != nil {
		return web.Fail(err)
	} else if password == "" {
		password = "b"
	}
	auth.ConfirmPassword(r, password) // want `^auth\.ConfirmPassword refuses nobody here, since its error is dropped: return web\.Fail\(err\) when its error isn't nil$`
	if err := auth.Authorize(r, Owner()); err != nil {
		return web.Fail(err)
	}
	auth.ConfirmPassword(r, password) // want `^auth\.ConfirmPassword refuses nobody here, since its error is dropped: return web\.Fail\(err\) when its error isn't nil$`
	login := auth.Attempt
	if err := login(r, "a", password, false); err != nil {
		return web.Fail(err)
	}
	auth.ConfirmPassword(r, password) // want `^auth\.ConfirmPassword refuses nobody here, since its error is dropped: return web\.Fail\(err\) when its error isn't nil$`
	if password == "" {
		return web.Abort(403)
	}
	auth.ConfirmPassword(r, password) // want `^auth\.ConfirmPassword refuses nobody here, since its error is dropped: return web\.Fail\(err\) when its error isn't nil$`
	attempts[0] = auth.Attempt(r, "a", password, false)
	if attempts[0] != nil {
		return web.Fail(attempts[0])
	}
	auth.ConfirmPassword(r, password) // want `^auth\.ConfirmPassword refuses nobody here, since its error is dropped: return web\.Fail\(err\) when its error isn't nil$`
	if err := attempts[0]; err != nil {
		return web.Fail(err)
	}
	auth.ConfirmPassword(r, password) // want `^auth\.ConfirmPassword refuses nobody here, since its error is dropped: return web\.Fail\(err\) when its error isn't nil$`
	if err := auth.Attempt(r, "a", password, false); err != nil {
	}
	auth.ConfirmPassword(r, password)                          // want `^auth\.ConfirmPassword refuses nobody here, since its error is dropped: return web\.Fail\(err\) when its error isn't nil$`
	if _ = auth.ConfirmPassword(r, password); password == "" { // want `^auth\.ConfirmPassword refuses nobody here, since its error is dropped: return web\.Fail\(err\) when its error isn't nil$`
		return done()
	}
	{
		auth.ConfirmPassword(r, password) // want `^auth\.ConfirmPassword refuses nobody here, since its error is dropped: return web\.Fail\(err\) when its error isn't nil$`
	}

	return done()
}
