package userless

import (
	"context"
	"errors"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/queue"
)

const refund = "orders:refund"

// Granted counts what the jobs do for a token with the scope, and Asked the runs of
// their methods.
var Granted, Asked int

func ask(can bool) {
	Asked++
	if can {
		Granted++
	}
}

// Scoped asks for a scope in Handle, which fails, and in Failed.
type Scoped struct{ OrderID int64 }

func (Scoped) JobOptions() queue.Options { return queue.Options{} }

func (j Scoped) Handle(ctx context.Context) error {
	Asked++
	if auth.TokenCan(ctx, refund) { // want `^auth\.TokenCan is always false here, since a job runs without the user who dispatched it: call it before the dispatch, and store the answer in a field of Scoped$`
		Granted++
	}
	if auth.TokenCan(ctx, refund) && j.OrderID > 0 { // want `^auth\.TokenCan is always false here, since a job runs without the user who dispatched it: call it before the dispatch, and store the answer in a field of Scoped$`
		Granted++
	}
	if !(j.OrderID < 0 || !auth.TokenCan(ctx, refund)) { // want `^auth\.TokenCan is always false here, since a job runs without the user who dispatched it: call it before the dispatch, and store the answer in a field of Scoped$`
		Granted++
	}
	for range 1 {
		if j.OrderID < 0 || !auth.TokenCan(ctx, refund) { // want `^auth\.TokenCan is always false here, since a job runs without the user who dispatched it: call it before the dispatch, and store the answer in a field of Scoped$`
			break
		}
		Granted++
	}
	var may = auth.TokenCan(ctx, refund) // want `^auth\.TokenCan is always false here, since a job runs without the user who dispatched it: call it before the dispatch, and store the answer in a field of Scoped$`
	if may {
		Granted++
	}
	can := (auth.TokenCan((ctx), "orders:read")) // want `^auth\.TokenCan is always false here, since a job runs without the user who dispatched it: call it before the dispatch, and store the answer in a field of Scoped$`
	if !can {
		return errors.New("the token lacks the scope")
	}
	Granted++

	return nil
}

func (Scoped) Failed(ctx context.Context, _ error) error {
	// Another user's policy asks this, and it gives true without a guard.
	if !auth.TokenCanFor(ctx, &User{ID: 7}, refund) {
		return errors.New("no")
	}
	Asked++
	if !auth.TokenCan(ctx, refund) { // want `^auth\.TokenCan is always false here, since a job runs without the user who dispatched it: call it before the dispatch, and store the answer in a field of Scoped$`
		return errors.New("the token lacks the scope")
	}
	Granted++

	return nil
}

// These have another answer for a job without a user.
type (
	Stored   struct{ MayRefund bool }
	Lasting  struct{ Scopes []string }
	Token    struct{}
	Personal struct{ UserID string }
	Signed   struct{}
	Wrapped  struct{}
	Checked  struct{ Scopes []string }
)

func (Stored) JobOptions() queue.Options   { return queue.Options{} }
func (Lasting) JobOptions() queue.Options  { return queue.Options{} }
func (Token) JobOptions() queue.Options    { return queue.Options{} }
func (Personal) JobOptions() queue.Options { return queue.Options{} }
func (Signed) JobOptions() queue.Options   { return queue.Options{} }
func (Wrapped) JobOptions() queue.Options  { return queue.Options{} }

func (j Stored) Handle(ctx context.Context) error {
	if !auth.TokenCan(ctx, refund) {
		if !j.MayRefund {
			return errors.New("no")
		}
	}

	return nil
}

func same(can bool) bool { return can }

func may(scopes []string, scope string) bool { return slices.Contains(scopes, scope) }

func (j Lasting) Handle(ctx context.Context) error {
	if auth.TokenCan(ctx, refund) || may(j.Scopes, refund) {
		Granted++
	}
	if !(auth.TokenCan(ctx, refund)) && !may(j.Scopes, refund) {
		return errors.New("no")
	}
	if auth.TokenCan(ctx, refund) {
		Granted++
	} else if may(j.Scopes, refund) {
		Granted++
	}
	switch {
	case auth.TokenCan(ctx, refund), may(j.Scopes, refund):
		Granted++
	}
	if same(auth.TokenCan(ctx, refund)) || []bool{auth.TokenCan(ctx, refund)}[0] || may(j.Scopes, refund) {
		Granted++
	}
	if auth.TokenCan(ctx, refund) == false && !may(j.Scopes, refund) {
		return errors.New("no")
	}
	if auth.TokenCan(ctx, refund) {
		return nil
	}
	if !auth.TokenCan(ctx, refund) {
		if !may(j.Scopes, refund) {
			return errors.New("no")
		}

		return nil
	}
	if !auth.TokenCan(ctx, refund) {
		Granted--
	}
	if may(j.Scopes, refund) {
		Granted++
	} else if auth.TokenCan(ctx, refund) {
		Granted++
	}
	if auth.TokenCan(ctx, refund) {
		Granted++
	} else {
		Asked++
	}
	ask(auth.TokenCan(ctx, refund))
	_ = auth.TokenCan(ctx, refund)
	var unused, both = 1, auth.TokenCan(ctx, refund)
	ask(both && unused > 0)
	can := same(auth.TokenCan(ctx, refund))
	if can || may(j.Scopes, refund) {
		Granted++
	}
	var allowed = auth.TokenCan(ctx, refund)
	if !allowed {
		allowed = may(j.Scopes, refund)
	}
	ask(allowed)
	var last bool
	last, count := auth.TokenCan(ctx, refund), 1
	ask(last && count > 0)
	first, err := j.first()
	ask(first)

	return err
}

func (j Lasting) first() (bool, error) { return may(j.Scopes, refund), nil }

func (Token) Handle(ctx context.Context) error {
	if auth.CurrentToken(ctx) != nil && !auth.TokenCan(ctx, refund) {
		return errors.New("no")
	}

	return nil
}

func (j Personal) Handle(ctx context.Context) error {
	if j.UserID != "" && !auth.TokenCan(ctx, refund) {
		return errors.New("no")
	}

	return nil
}

func (Signed) Handle(ctx context.Context) error {
	ctx = auth.WithUser(ctx, &User{ID: 7})
	ask(auth.TokenCan(ctx, refund))

	return nil
}

func (Checked) JobOptions() queue.Options { return queue.Options{} }

func (j Checked) may(scope string) bool { return may(j.Scopes, scope) }

func (j Checked) Handle(ctx context.Context) error {
	if !auth.TokenCan(ctx, refund) {
		if !j.may(refund) {
			return errors.New("no")
		}
	}

	return nil
}

func refunds(ctx context.Context) bool { return auth.TokenCan(ctx, refund) }

func (Wrapped) Handle(ctx context.Context) error {
	ask(refunds(ctx))

	return nil
}
