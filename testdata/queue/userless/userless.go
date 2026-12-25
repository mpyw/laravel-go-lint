// Package userless holds the cases of the jobs that read a user from their context,
// which queuejob checks. The oracle dispatches Note, Draft, Audit, and Listed, as a user
// who is logged in, and they must see none.
package userless

import (
	"context"
	"errors"

	"go.laravel.com/ai"
	"go.laravel.com/auth"
	"go.laravel.com/queue"
)

// Seen are what the jobs have read.
var Seen []string

// User is a user.
type User struct{ ID int64 }

func (u User) AuthIdentifier() string    { return "7" }
func (u User) AuthPassword() string      { return "" }
func (u User) AuthRememberToken() string { return "" }

// Note reads the user's ID in Handle, which fails, and in Failed. It is listed below.
type Note struct{ UserID int64 }

func (Note) Handle(ctx context.Context) error {
	Seen = append(Seen, auth.ID(ctx)) // want `auth\.ID is empty here, since a job runs without the user who dispatched it: store the user's ID in a field of Note`

	return errors.New("the note isn't written")
}

func (Note) Failed(ctx context.Context, _ error) error {
	Seen = append(Seen, auth.ID(ctx)) // want `auth\.ID is empty here, since a job runs without the user who dispatched it: store the user's ID in a field of Note`

	return nil
}

// Draft is known to be a job by its options.
type Draft struct{}

func (*Draft) JobOptions() queue.Options { return queue.Options{} }

func (*Draft) Handle(ctx context.Context) error {
	read := func() {
		Seen = append(Seen, ai.OwnerFromContext(ctx).UserID) // want `ai\.OwnerFromContext gives an Owner without a user here, since a job runs without the user who dispatched it, and ai checks no owner for such an Owner: store the user's ID in a field of Draft, and give that to ai\.OwnerFor`
	}
	read()

	return nil
}

// Audit is known by its dispatch.
type Audit struct{}

func (Audit) Handle(ctx context.Context) error {
	see := func(id string) { Seen = append(Seen, id) }
	see(auth.ID((ctx))) // want `auth\.ID is empty here, since a job runs without the user who dispatched it: store the user's ID in a field of Audit`

	return nil
}

// Dispatch dispatches Audit.
func Dispatch(ctx context.Context) error {
	_, err := queue.Dispatch(ctx, Audit{})

	return err
}

// Listed are the jobs of the application.
var Listed = []any{Note{}}

// Attached gives its context the user first.
type Attached struct{}

func (Attached) Handle(ctx context.Context) error {
	ctx = auth.WithUser(ctx, &User{ID: 7})
	Seen = append(Seen, auth.ID(ctx))

	return nil
}

func (Attached) Failed(ctx context.Context, _ error) error {
	signed := auth.WithUser(ctx, &User{ID: 7})
	Seen = append(Seen, auth.ID(signed))

	return nil
}

// Guarded has a middleware, which may give the context a user.
type Guarded struct{}

func (Guarded) Middleware() []queue.Middleware { return nil }

func (Guarded) Handle(ctx context.Context) error {
	Seen = append(Seen, auth.ID(ctx))

	return nil
}

// Direct is run by the package too, with whatever context it has.
type Direct struct{}

func (Direct) Handle(ctx context.Context) error {
	Seen = append(Seen, auth.ID(ctx))

	return nil
}

// Now runs Direct for a request.
func Now(ctx context.Context) error { return Direct{}.Handle(ctx) }

// Helped reads the user in a function that a request may call too.
type Helped struct{}

func who(ctx context.Context) string { return auth.ID(ctx) }

func (Helped) Handle(ctx context.Context) error {
	Seen = append(Seen, who(ctx))

	return nil
}

// Nameless has no name for its context.
type Nameless struct{}

func (Nameless) Handle(context.Context) error { return nil }

// Command is no job that the package knows of.
type Command struct{}

func (Command) Handle(ctx context.Context) error {
	Seen = append(Seen, auth.ID(ctx))

	return nil
}

// Handler is no job.
type Handler struct{}

func (Handler) Show(ctx context.Context) string { return auth.ID(ctx) }

var others = []any{Attached{}, Guarded{}, Direct{}, Helped{}, Nameless{}, Handler{}}
