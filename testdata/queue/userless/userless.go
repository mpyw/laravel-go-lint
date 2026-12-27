// Package userless holds the cases of the jobs that read a user from their context,
// which queuejob checks. The oracle dispatches Note, Draft, Audit, Labeled, and
// Chat, as a user who is logged in, and they must see none. Those of scopes.go must
// have no scope.
package userless

import (
	"cmp"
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
		Seen = append(Seen, ai.OwnerFromContext(ctx).UserID) // want `^this Owner has no user, so ai can read anyone's conversation with it, or store one without its user, since a job runs without the user who dispatched it: store the user's ID in a field of Draft, and pass that to ai\.OwnerFor$`
	}
	read()

	return nil
}

// Chat gives ai the Owner of its context. The oracle dispatches it for the conversation of
// another user, which each case but the last two gets.
type Chat struct {
	ID   ai.ConversationID
	Case int
}

func (Chat) JobOptions() queue.Options { return queue.Options{} }

func (j Chat) Handle(ctx context.Context) error {
	store := ai.Conversations()
	var err error
	switch j.Case {
	case 0:
		_, err = ai.Prompt("hi").Continue(j.ID, ai.OwnerFromContext(ctx)).Run(ctx) // want `^this Owner has no user, so ai doesn't check whose conversation it is, since a job runs without the user who dispatched it: store the user's ID in a field of Chat, and pass that to ai\.OwnerFor$`
	case 1:
		_, err = store.Find(ctx, j.ID, (ai.OwnerFromContext(ctx))) // want `^this Owner has no user, so ai doesn't check whose conversation it is, since a job runs without the user who dispatched it: store the user's ID in a field of Chat, and pass that to ai\.OwnerFor$`
	case 2:
		_, err = store.Messages(ctx, j.ID, ai.OwnerFromContext(ctx)) // want `^this Owner has no user, so ai doesn't check whose conversation it is, since a job runs without the user who dispatched it: store the user's ID in a field of Chat, and pass that to ai\.OwnerFor$`
	case 3:
		_, err = store.RecentMessages(ctx, j.ID, 5, ai.OwnerFromContext(ctx)) // want `^this Owner has no user, so ai doesn't check whose conversation it is, since a job runs without the user who dispatched it: store the user's ID in a field of Chat, and pass that to ai\.OwnerFor$`
	case 4:
		_, err = ai.Prompt("hi").Conversation(j.ID, ai.OwnerFromContext(ctx)).Run(ctx) // want `^this Owner has no user, so ai can read anyone's conversation with it, or store one without its user, since a job runs without the user who dispatched it: store the user's ID in a field of Chat, and pass that to ai\.OwnerFor$`
	case 5:
		owner := ai.OwnerFromContext(ctx) // want `^this Owner has no user, so ai can read anyone's conversation with it, or store one without its user, since a job runs without the user who dispatched it: store the user's ID in a field of Chat, and pass that to ai\.OwnerFor$`
		_, err = store.Find(ctx, j.ID, owner)
	case 6:
		err = store.Delete(ctx, j.ID, ai.OwnerFromContext(ctx)) // want `^this Owner has no user, so ai doesn't check whose conversation it is, since a job runs without the user who dispatched it: store the user's ID in a field of Chat, and pass that to ai\.OwnerFor$`
	case 7:
		_, err = ai.Agent("helper").Resume(j.ID, ai.Approve("call"), ai.OwnerFromContext(ctx)).Run(ctx) // want `^this Owner has no user, so ai doesn't check whose conversation it is, since a job runs without the user who dispatched it: store the user's ID in a field of Chat, and pass that to ai\.OwnerFor$`
	case 8:
		_, err = ai.Prompt("hi").Continue(j.ID).ForUser(ai.OwnerFromContext(ctx)).Run(ctx) // want `^this Owner has no user, so ai can read anyone's conversation with it, or store one without its user, since a job runs without the user who dispatched it: store the user's ID in a field of Chat, and pass that to ai\.OwnerFor$`
	case 9:
		_, err = ai.Prompt("hi").ForUser(ai.OwnerFromContext(ctx)).Continue(j.ID).Run(ctx) // want `^this Owner has no user, so ai can read anyone's conversation with it, or store one without its user, since a job runs without the user who dispatched it: store the user's ID in a field of Chat, and pass that to ai\.OwnerFor$`
	case 10:
		_, err = ai.Prompt("hi").ForUser(ai.OwnerFromContext(ctx)).Run(ctx) // want `^this Owner has no user, so ai can read anyone's conversation with it, or store one without its user, since a job runs without the user who dispatched it: store the user's ID in a field of Chat, and pass that to ai\.OwnerFor$`
	case 11:
		var listed []ai.Conversation
		listed, err = store.ListFor(ctx, ai.OwnerFromContext(ctx), 5) // want `^this Owner has no user, so ai lists no conversation, since a job runs without the user who dispatched it: store the user's ID in a field of Chat, and pass that to ai\.OwnerFor$`
		if len(listed) != 0 {
			err = errors.New("the job lists a conversation")
		}
	}

	return err
}

// Audit is known by its dispatch.
type Audit struct{}

func (Audit) Handle(ctx context.Context) error {
	see := func(id string) { Seen = append(Seen, id) }
	see(auth.ID((ctx))) // want `auth\.ID is empty here, since a job runs without the user who dispatched it: store the user's ID in a field of Audit`

	return nil
}

// Labeled compares the read with no empty value.
type Labeled struct{}

func (Labeled) JobOptions() queue.Options { return queue.Options{} }

func (Labeled) Handle(ctx context.Context) error {
	label := "user "
	label = label + auth.ID(ctx)                  // want `auth\.ID is empty here, since a job runs without the user who dispatched it: store the user's ID in a field of Labeled`
	if label == "user 7" || auth.ID(ctx) == "7" { // want `auth\.ID is empty here, since a job runs without the user who dispatched it: store the user's ID in a field of Labeled`
		return errors.New("the job has a user")
	}
	Seen = append(Seen, auth.ID(ctx)) // want `auth\.ID is empty here, since a job runs without the user who dispatched it: store the user's ID in a field of Labeled`

	return nil
}

// Dispatch dispatches Audit.
func Dispatch(ctx context.Context) error {
	_, err := queue.Dispatch(ctx, Audit{})

	return err
}

// Listed are the jobs of the application.
var Listed = []any{Note{}}

// Fallback and the next ask whether the read is empty, so they know that it may be.
type Fallback struct{ UserID string }

func (j Fallback) Handle(ctx context.Context) error {
	id := auth.ID(ctx)
	if id == "" {
		id = j.UserID
	}
	Seen = append(Seen, id)

	return nil
}

func (Fallback) JobOptions() queue.Options { return queue.Options{} }

type Refused struct{ UserID string }

func (j Refused) Handle(ctx context.Context) error {
	if "" == auth.ID(ctx) {
		return errors.New("no user")
	}
	Seen = append(Seen, auth.ID(ctx), j.UserID)

	return nil
}

func (Refused) JobOptions() queue.Options { return queue.Options{} }

type Owned struct{ UserID string }

func (j Owned) Handle(ctx context.Context) error {
	owner := ai.OwnerFromContext(ctx)
	if owner == (ai.Owner{}) {
		owner.UserID = j.UserID
	}
	Seen = append(Seen, owner.UserID)

	return nil
}

func (Owned) JobOptions() queue.Options { return queue.Options{} }

type Partly struct{ UserID string }

func (j Partly) Handle(ctx context.Context) error {
	var owner = ai.OwnerFromContext(ctx)
	if len(owner.UserID) == 0 {
		owner.UserID = j.UserID
	}
	Seen = append(Seen, owner.UserID)

	return nil
}

func (Partly) JobOptions() queue.Options { return queue.Options{} }

type Copied struct{ UserID string }

func (j Copied) Handle(ctx context.Context) error {
	var none, user string
	for range 2 {
		if user != none {
			Seen = append(Seen, user)
		}
		id := auth.ID(ctx)
		user = id
	}
	Seen = append(Seen, j.UserID)

	return nil
}

func (Copied) JobOptions() queue.Options { return queue.Options{} }

type Switched struct{ UserID string }

func (j Switched) Handle(ctx context.Context) error {
	switch id := auth.ID(ctx); id {
	case "":
		Seen = append(Seen, j.UserID)
	default:
		Seen = append(Seen, id)
	}

	return nil
}

func (Switched) JobOptions() queue.Options { return queue.Options{} }

type Either struct{ UserID string }

func (j Either) Handle(ctx context.Context) error {
	Seen = append(Seen, cmp.Or(auth.ID(ctx), j.UserID))

	return nil
}

func (Either) JobOptions() queue.Options { return queue.Options{} }

// Renamed asks of the context under another name.
type Renamed struct{ UserID string }

func (j Renamed) Handle(ctx context.Context) error {
	same := ctx
	if auth.ID(same) == "" {
		Seen = append(Seen, j.UserID)

		return nil
	}
	Seen = append(Seen, auth.ID(ctx))

	return nil
}

func (Renamed) JobOptions() queue.Options { return queue.Options{} }

type Pointed struct{ UserID string }

func (j Pointed) Handle(ctx context.Context) error {
	var owner ai.Owner
	to := &owner
	*to = ai.OwnerFromContext(ctx)
	if owner == (ai.Owner{}) {
		owner.UserID = j.UserID
	}
	Seen = append(Seen, owner.UserID)

	return nil
}

func (Pointed) JobOptions() queue.Options { return queue.Options{} }

type Sent struct{ UserID string }

func (j Sent) Handle(ctx context.Context) error {
	ids := make(chan string, 1)
	ids <- auth.ID(ctx)
	id := <-ids
	if id == "" {
		id = j.UserID
	}
	Seen = append(Seen, id)

	return nil
}

func (Sent) JobOptions() queue.Options { return queue.Options{} }

type Ranged struct{ UserID string }

func (j Ranged) Handle(ctx context.Context) error {
	for _, id := range []string{auth.ID(ctx), j.UserID} {
		if id != "" {
			Seen = append(Seen, id)
		}
	}

	return nil
}

func (Ranged) JobOptions() queue.Options { return queue.Options{} }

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
