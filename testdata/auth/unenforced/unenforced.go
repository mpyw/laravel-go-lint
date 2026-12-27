// Package unenforced holds checks of who may do what whose outcome is dropped.
package unenforced

import (
	"context"
	"errors"
	"net/url"

	"go.laravel.com/auth"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"example.com/app/auth/user"
)

// Done is set by the code after a check, which only the owner may reach.
var Done bool

// A Case has one check twice. The code after it in Dropped runs for everyone, and the code
// after it in Kept, which follows the report, runs only for the owner.
type Case[T any] struct {
	Dropped, Kept T
}

type (
	// A Handler answers a request.
	Handler = func(r *web.Request) *web.Response
	// A Failing function gives an error.
	Failing = func(ctx context.Context) error
	// A Plain function gives nothing.
	Plain = func(ctx context.Context)
)

// Owner lets only the member 2 do it.
func Owner() auth.Ability[user.Member] {
	return func(_ context.Context, member *user.Member) error {
		return auth.Allow(member.ID == 2)
	}
}

// Seen is Owner for guests too.
func Seen() auth.GuestAbility[user.Member] {
	return func(_ context.Context, member *user.Member) error {
		return auth.Allow(member != nil && member.ID == 2)
	}
}

func done() *web.Response {
	Done = true

	return web.NoContent()
}

// Handlers are the cases of handlers.
var Handlers = []Case[Handler]{
	{
		func(r *web.Request) *web.Response {
			auth.Authorize(r, Owner()) // want `^auth\.Authorize refuses nobody here, since its error is dropped: return web\.Fail\(err\) when its error isn't nil$`
			return done()
		},
		func(r *web.Request) *web.Response {
			if err := auth.Authorize(r, Owner()); err != nil {
				return web.Fail(err)
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			_ = auth.AuthorizeFor(r, r.User[user.Member](), Owner()) // want `^auth\.AuthorizeFor refuses nobody here, since its error is dropped: return web\.Fail\(err\) when its error isn't nil$`
			return done()
		},
		func(r *web.Request) *web.Response {
			if err := auth.AuthorizeFor(r, r.User[user.Member](), Owner()); err != nil {
				return web.Fail(err)
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			_, _ = auth.Can(r, Owner()) // want `^auth\.Can refuses nobody here, since its answer is dropped: call auth\.Authorize, and return web\.Fail\(err\) when its error isn't nil$`
			return done()
		},
		func(r *web.Request) *web.Response {
			if err := auth.Authorize(r, Owner()); err != nil {
				return web.Fail(err)
			}
			return done()
		},
	},

	// The error of these is no denial.
	{
		func(r *web.Request) *web.Response {
			_, err := auth.Can(r, Owner()) // want `^auth\.Can refuses nobody here, since it returns false, not an error, for a user who may not: call auth\.Authorize, and stop when it returns an error$`
			if err != nil {
				return web.Fail(err)
			}
			return done()
		},
		func(r *web.Request) *web.Response {
			err := auth.Authorize(r, Owner())
			if err != nil {
				return web.Fail(err)
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			if _, err := auth.Allows(r, r.User[user.Member](), Owner()); err != nil { // want `^auth\.Allows refuses nobody here, since it returns false, not an error, for a user who may not: call auth\.AuthorizeFor, and stop when it returns an error$`
				return web.Fail(err)
			}
			return done()
		},
		func(r *web.Request) *web.Response {
			if err := auth.AuthorizeFor(r, r.User[user.Member](), Owner()); err != nil {
				return web.Fail(err)
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			var _, err = Owner().Allowed(r) // want `^Ability\.Allowed refuses nobody here, since it returns false, not an error, for a user who may not: call auth\.Authorize with the ability, and stop when it returns an error$`
			if err != nil {
				return web.Fail(err)
			}
			return done()
		},
		func(r *web.Request) *web.Response {
			var err = auth.Authorize(r, Owner())
			if err != nil {
				return web.Fail(err)
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			_, err := Seen().Allowed(r) // want `^GuestAbility\.Allowed refuses nobody here, since it returns false, not an error, for a user who may not: call auth\.Authorize with the ability, and stop when it returns an error$`
			if err != nil {
				return web.Fail(err)
			}
			return done()
		},
		func(r *web.Request) *web.Response {
			err := auth.Authorize(r, Seen())
			if err != nil {
				return web.Fail(err)
			}
			return done()
		},
	},

	// These make a refusal that nobody gets.
	{
		func(r *web.Request) *web.Response {
			if err := auth.Authorize(r, Owner()); err != nil {
				web.Fail(err) // want `^web\.Fail refuses nobody here, since its response is dropped: return it$`
			}
			return done()
		},
		func(r *web.Request) *web.Response {
			if err := auth.Authorize(r, Owner()); err != nil {
				return web.Fail(err)
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			if r.User[user.Member]().ID != 2 {
				(web.Abort(403)) // want `^web\.Abort refuses nobody here, since its response is dropped: return it$`
			}
			return done()
		},
		func(r *web.Request) *web.Response {
			if r.User[user.Member]().ID != 2 {
				return web.Abort(403)
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			if r.User[user.Member]().ID != 2 {
				web.Abortf(403, "The post isn't yours.") // want `^web\.Abortf refuses nobody here, since its response is dropped: return it$`
			}
			return done()
		},
		func(r *web.Request) *web.Response {
			if r.User[user.Member]().ID != 2 {
				return web.Abortf(403, "The post isn't yours.")
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			if r.User[user.Member]().ID != 2 {
				web.Invalid("post", "The post isn't yours.") // want `^web\.Invalid refuses nobody here, since its response is dropped: return it$`
			}
			return done()
		},
		func(r *web.Request) *web.Response {
			if r.User[user.Member]().ID != 2 {
				return web.Invalid("post", "The post isn't yours.")
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			if r.User[user.Member]().ID != 2 {
				web.InvalidErrors(nil) // want `^web\.InvalidErrors refuses nobody here, since its response is dropped: return it$`
			}
			return done()
		},
		func(r *web.Request) *web.Response {
			if r.User[user.Member]().ID != 2 {
				return web.InvalidErrors(nil)
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			if r.User[user.Member]().ID != 2 {
				web.Redirect("/login") // want `^web\.Redirect does nothing here, since its response is dropped: return it$`
			}
			return done()
		},
		func(r *web.Request) *web.Response {
			if r.User[user.Member]().ID != 2 {
				return web.Redirect("/login")
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			if r.User[user.Member]().ID != 2 {
				web.RedirectRoute("login") // want `^web\.RedirectRoute does nothing here, since its response is dropped: return it$`
			}
			return done()
		},
		func(r *web.Request) *web.Response {
			if r.User[user.Member]().ID != 2 {
				return web.RedirectRoute("login")
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			if r.User[user.Member]().ID != 2 {
				web.Back().With("status", "The post isn't yours.").WithInput() // want `^web\.Back does nothing here, since its response is dropped: return it$`
			}
			return done()
		},
		func(r *web.Request) *web.Response {
			if r.User[user.Member]().ID != 2 {
				return web.Back().With("status", "The post isn't yours.").WithInput()
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			if r.User[user.Member]().ID != 2 {
				auth.DenyAsNotFound() // want `^auth\.DenyAsNotFound refuses nobody here, since its error is dropped: return web\.Fail with it$`
			}
			return done()
		},
		func(r *web.Request) *web.Response {
			if r.User[user.Member]().ID != 2 {
				return web.Fail(auth.DenyAsNotFound())
			}
			return done()
		},
	},
}

// Failings are the cases of functions that give an error.
var Failings = []Case[Failing]{
	{
		func(ctx context.Context) error {
			auth.Authorize(ctx, Owner()) // want `^auth\.Authorize refuses nobody here, since its error is dropped: return its error when it isn't nil$`
			done()
			return nil
		},
		func(ctx context.Context) error {
			if err := auth.Authorize(ctx, Owner()); err != nil {
				return err
			}
			done()
			return nil
		},
	},
	{
		func(ctx context.Context) error {
			auth.Allows(ctx, auth.User[user.Member](ctx), Owner()) // want `^auth\.Allows refuses nobody here, since its answer is dropped: call auth\.AuthorizeFor, and return its error when it isn't nil$`
			done()
			return nil
		},
		func(ctx context.Context) error {
			if err := auth.AuthorizeFor(ctx, auth.User[user.Member](ctx), Owner()); err != nil {
				return err
			}
			done()
			return nil
		},
	},
	{
		func(ctx context.Context) error {
			auth.Allow(auth.User[user.Member](ctx).ID == 2) // want `^auth\.Allow refuses nobody here, since its error is dropped: return its error when it isn't nil$`
			done()
			return nil
		},
		func(ctx context.Context) error {
			if err := auth.Allow(auth.User[user.Member](ctx).ID == 2); err != nil {
				return err
			}
			done()
			return nil
		},
	},
	{
		func(ctx context.Context) error {
			if auth.User[user.Member](ctx).ID != 2 {
				auth.Deny("You don't own it.") // want `^auth\.Deny refuses nobody here, since its error is dropped: return it$`
			}
			done()
			return nil
		},
		func(ctx context.Context) error {
			if auth.User[user.Member](ctx).ID != 2 {
				return auth.Deny("You don't own it.")
			}
			done()
			return nil
		},
	},
	{
		func(ctx context.Context) error {
			if auth.User[user.Member](ctx).ID != 2 {
				auth.DenyWithStatus(401) // want `^auth\.DenyWithStatus refuses nobody here, since its error is dropped: return it$`
			}
			done()
			return nil
		},
		func(ctx context.Context) error {
			if auth.User[user.Member](ctx).ID != 2 {
				return auth.DenyWithStatus(401)
			}
			done()
			return nil
		},
	},
	{
		func(ctx context.Context) error {
			if auth.User[user.Member](ctx).ID != 2 {
				web.Errorf(403, "You don't own it.") // want `^web\.Errorf refuses nobody here, since its error is dropped: return it$`
			}
			done()
			return nil
		},
		func(ctx context.Context) error {
			if auth.User[user.Member](ctx).ID != 2 {
				return web.Errorf(403, "You don't own it.")
			}
			done()
			return nil
		},
	},
}

// Plains are the cases of functions that give nothing, which are declared.
var Plains = []Case[Plain]{
	{droppedError, keptError},
	{droppedAnswer, keptAnswer},
}

func droppedError(ctx context.Context) {
	auth.Authorize(ctx, Owner()) // want `^auth\.Authorize refuses nobody here, since its error is dropped: stop when its error isn't nil$`
	done()
}

func keptError(ctx context.Context) {
	if err := auth.Authorize(ctx, Owner()); err != nil {
		return
	}
	done()
}

func droppedAnswer(ctx context.Context) {
	Owner().Allowed(ctx) // want `^Ability\.Allowed refuses nobody here, since its answer is dropped: call auth\.Authorize with the ability, and stop when its error isn't nil$`
	done()
}

func keptAnswer(ctx context.Context) {
	if err := auth.Authorize(ctx, Owner()); err != nil {
		return
	}
	done()
}

// Enrolled is a user who logs in with a second factor.
type Enrolled struct{ user.Member }

// TwoFactorCredentials are there for each of them.
func (Enrolled) TwoFactorCredentials() *auth.TwoFactorCredentials {
	return new(auth.TwoFactorCredentials)
}

// TwoFactorAccount is the name that an authenticator shows.
func (Enrolled) TwoFactorAccount() string { return "ada" }

// Strangers are the checks of something else than the member. In the oracle's request, which
// a guest with a session makes to an unsigned URL, for an account with another password, each
// refuses.
var Strangers = []Case[Handler]{
	{
		func(r *web.Request) *web.Response {
			auth.ConfirmPassword(r, "wrong") // want `^auth\.ConfirmPassword refuses nobody here, since its error is dropped: return web\.Fail\(err\) when its error isn't nil$`
			return done()
		},
		func(r *web.Request) *web.Response {
			if err := auth.ConfirmPassword(r, "wrong"); err != nil {
				return web.Fail(err)
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			auth.LogoutOtherDevices(r, "wrong") // want `^auth\.LogoutOtherDevices refuses nobody here, since its error is dropped: return web\.Fail\(err\) when its error isn't nil$`
			return done()
		},
		func(r *web.Request) *web.Response {
			if err := auth.LogoutOtherDevices(r, "wrong"); err != nil {
				return web.Fail(err)
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			auth.LoginWithTwoFactor(r, &Enrolled{}, false) // want `^auth\.LoginWithTwoFactor refuses nobody here, since its error is dropped: return web\.Fail\(err\) when its error isn't nil$`
			return done()
		},
		func(r *web.Request) *web.Response {
			if err := auth.LoginWithTwoFactor(r, &Enrolled{}, false); err != nil {
				return web.Fail(err)
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			auth.CompleteTwoFactorChallenge(r, "123456") // want `^auth\.CompleteTwoFactorChallenge refuses nobody here, since its error is dropped: return web\.Fail\(err\) when its error isn't nil$`
			return done()
		},
		func(r *web.Request) *web.Response {
			if err := auth.CompleteTwoFactorChallenge(r, "123456"); err != nil {
				return web.Fail(err)
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			auth.ConfirmTwoFactor(r, "123456") // want `^auth\.ConfirmTwoFactor refuses nobody here, since its error is dropped: return web\.Fail\(err\) when its error isn't nil$`
			return done()
		},
		func(r *web.Request) *web.Response {
			if err := auth.ConfirmTwoFactor(r, "123456"); err != nil {
				return web.Fail(err)
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			_, _ = auth.VerifyTwoFactor(r, &Enrolled{}, "123456") // want `^auth\.VerifyTwoFactor refuses nobody here, since its error is dropped: return web\.Fail\(err\) when its error isn't nil$`
			return done()
		},
		func(r *web.Request) *web.Response {
			if _, err := auth.VerifyTwoFactor(r, &Enrolled{}, "123456"); err != nil {
				return web.Fail(err)
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			auth.TokenCan(r, "orders:write") // want `^auth\.TokenCan refuses nobody here, since its answer is dropped: return web\.Abort\(403\) when it is false$`
			return done()
		},
		func(r *web.Request) *web.Response {
			if !auth.TokenCan(r, "orders:write") {
				return web.Abort(403)
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			auth.TokenCanFor(r, r.User[Enrolled](), "orders:write") // want `^auth\.TokenCanFor refuses nobody here, since its answer is dropped: return web\.Abort\(403\) when it is false$`
			return done()
		},
		func(r *web.Request) *web.Response {
			if !auth.TokenCanFor(r, r.User[Enrolled](), "orders:write") {
				return web.Abort(403)
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			auth.PersonalAccessToken{Scopes: []string{"orders:read"}}.Can("orders:write") // want `^PersonalAccessToken\.Can refuses nobody here, since its answer is dropped: return web\.Abort\(403\) when it is false$`
			return done()
		},
		func(r *web.Request) *web.Response {
			if !(auth.PersonalAccessToken{Scopes: []string{"orders:read"}}.Can("orders:write")) {
				return web.Abort(403)
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			auth.Authenticated(r) // want `^auth\.Authenticated refuses nobody here, since its error is dropped: return web\.Fail\(err\) when its error isn't nil$`
			return done()
		},
		func(r *web.Request) *web.Response {
			if err := auth.Authenticated(r); err != nil {
				return web.Fail(err)
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			auth.CheckPassword(r, "secret") // want `^auth\.CheckPassword refuses nobody here, since its answer is dropped: return web\.Abort\(403\) when it is false$`
			return done()
		},
		func(r *web.Request) *web.Response {
			if !auth.CheckPassword(r, "secret") {
				return web.Abort(403)
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			r.HasValidSignature() // want `^Request\.HasValidSignature refuses nobody here, since its answer is dropped: return web\.Abort\(403\) when it is false$`
			return done()
		},
		func(r *web.Request) *web.Response {
			if !r.HasValidSignature() {
				return web.Abort(403)
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			urls.Verify(r, r.URL) // want `^urls\.Verify refuses nobody here, since its error is dropped: return web\.Abort\(403\) when its error isn't nil$`
			return done()
		},
		func(r *web.Request) *web.Response {
			if err := urls.Verify(r, r.URL); err != nil {
				return web.Abort(403)
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			(&urls.Generator{Key: "key"}).Verify(r.URL) // want `^Generator\.Verify refuses nobody here, since its error is dropped: return web\.Abort\(403\) when its error isn't nil$`
			return done()
		},
		func(r *web.Request) *web.Response {
			if err := (&urls.Generator{Key: "key"}).Verify(r.URL); err != nil {
				return web.Abort(403)
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			_, err := auth.Validate[user.Member](r, "a@example.com", "wrong") // want `^auth\.Validate refuses nobody here, since its user, nil for a wrong password, is dropped: stop when the user is nil$`
			if err != nil {
				return web.Fail(err)
			}
			return done()
		},
		func(r *web.Request) *web.Response {
			member, err := auth.Validate[user.Member](r, "a@example.com", "wrong")
			if err != nil {
				return web.Fail(err)
			}
			if member == nil {
				return web.Abort(403)
			}
			return done()
		},
	},
	{
		func(r *web.Request) *web.Response {
			_, err := auth.ValidateResetToken[user.Member](r, "a@example.com", "wrong") // want `^auth\.ValidateResetToken refuses nobody here, since its user, nil for a wrong or expired token, is dropped: stop when the user is nil$`
			if err != nil {
				return web.Fail(err)
			}
			return done()
		},
		func(r *web.Request) *web.Response {
			member, err := auth.ValidateResetToken[user.Member](r, "a@example.com", "wrong")
			if err != nil {
				return web.Fail(err)
			}
			if member == nil {
				return web.Abort(403)
			}
			return done()
		},
	},
}

// Links are checks of an unsigned link in functions that give an error.
var Links = []Case[Failing]{
	{
		func(ctx context.Context) error {
			urls.Verify(ctx, &url.URL{Path: "/invoice"}) // want `^urls\.Verify refuses nobody here, since its error is dropped: return web\.Errorf\(403, "Invalid signature\."\) when its error isn't nil$`
			done()
			return nil
		},
		func(ctx context.Context) error {
			if err := urls.Verify(ctx, &url.URL{Path: "/invoice"}); err != nil {
				return web.Errorf(403, "Invalid signature.")
			}
			done()
			return nil
		},
	},
}

// NoFix are the calls where a return doesn't stop the code that the check is for, or can't
// give the refusal. The oracle doesn't run them.
func NoFix(r *web.Request, posts []int) {
	each := func(run func(int)) {
		for _, post := range posts {
			run(post)
		}
	}
	each(func(int) {
		auth.Authorize(r, Owner()) // want `^auth\.Authorize refuses nobody here, since its error is dropped$`
	})
	each(func(int) {
		_, _ = auth.Can(r, Owner()) // want `^auth\.Can refuses nobody here, since its answer is dropped$`
	})
	each(func(int) {
		r.HasValidSignature() // want `^Request\.HasValidSignature refuses nobody here, since its answer is dropped$`
	})
	each(func(int) {
		auth.Validate[user.Member](r, "a", "b") // want `^auth\.Validate refuses nobody here, since its user, nil for a wrong password, is dropped$`
	})
	defer auth.Authorize(r, Owner()) // want `^auth\.Authorize refuses nobody here, since its error is dropped$`
	go auth.Authorize(r, Owner())    // want `^auth\.Authorize refuses nobody here, since its error is dropped$`
	web.Fail(errors.New("no"))       // want `^web\.Fail refuses nobody here, since its response is dropped$`
	auth.Deny("no")                  // want `^auth\.Deny refuses nobody here, since its error is dropped$`
}

// Counted has a result that is no refusal.
func Counted(ctx context.Context) int {
	auth.Authorize(ctx, Owner()) // want `^auth\.Authorize refuses nobody here, since its error is dropped: stop when its error isn't nil$`

	return 1
}

// Signed gives an error, and its check a bool.
func Signed(r *web.Request) (int, error) {
	r.HasValidSignature() // want `^Request\.HasValidSignature refuses nobody here, since its answer is dropped: return an error when it is false$`

	return 1, nil
}

// Visited gives nothing, and its check a bool.
func Visited(r *web.Request) {
	r.HasValidSignature() // want `^Request\.HasValidSignature refuses nobody here, since its answer is dropped: stop when it is false$`
	urls.Verify(r, r.URL) // want `^urls\.Verify refuses nobody here, since its error is dropped: stop when its error isn't nil$`
}

// Paired drops one of two checks.
func Paired(ctx context.Context) error {
	err, _ := auth.Authorize(ctx, Owner()), auth.Authorize(ctx, Seen()) // want `^auth\.Authorize refuses nobody here, since its error is dropped: return its error when it isn't nil$`

	return err
}
