package unenforced

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"example.com/app/auth/user"
)

// allowed isn't in a function, so it stops nothing.
var _ = auth.Allow(true)

// Silent are the calls without a report.
func Silent(r *web.Request, res *web.Response) *web.Response {
	// A false answer refuses, also when the check fails.
	if ok, _ := auth.Can(r, Owner()); !ok {
		return web.Abort(403)
	}

	// The user is kept, which is nil for a refusal.
	member, _ := auth.Validate[user.Member](r, "a", "b")
	if member == nil {
		return web.Abort(403)
	}

	// These give an error for a refusal.
	if _, err := auth.Validate[user.Member](r, "a", "b"); err != nil {
		return web.Fail(err)
	}
	if _, err := auth.ValidateResetToken[user.Member](r, "a", "b"); err != nil {
		return web.Fail(err)
	}
	if _, err := auth.ResetPassword[user.Member](r, "a", "b", "c"); err != nil {
		return web.Fail(err)
	}
	if _, err := auth.VerifyTwoFactor(r, &Enrolled{}, "123456"); err != nil {
		return web.Fail(err)
	}
	if _, err := rate.Attempt(r, "a", rate.PerMinute(1)); err != nil {
		return web.Fail(err)
	}

	// The code calls it to see whether the route has a guard.
	auth.Check(r)

	// It takes as long as for a known user.
	hash.Check("secret", "")

	// These change a response that the code has.
	res.WithHeader("X-Team", "1")
	res.WithStatus(403)
	(*web.Response).WithStatus(web.Abort(403), 404)

	// It makes a response that is no refusal.
	web.Text("no").WithStatus(403)
	_ = web.Abort(403).Cause()

	// The check is in a variable.
	check := auth.Authorize[user.Member, auth.Ability[user.Member]]
	check(r, Owner())

	// The error is kept, though nothing reads it before the next.
	err := auth.Authorize(r, Owner())
	err = auth.Authorize(r, Seen())
	_ = err

	ch := make(chan error, 1)
	ch <- auth.Authorize(r, Owner())
	<-ch
	var _ int

	return web.Fail(err)
}

// Authorize is another function.
func Authorize(context.Context) error { return nil }

// Other calls it, and gets two results of a function that is no check.
func Other(ctx context.Context) {
	Authorize(ctx)
	_, err := auth.Found(auth.User[user.Member](ctx), nil)
	_ = err
}
