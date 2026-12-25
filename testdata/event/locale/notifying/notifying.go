// Package notifying notifies recipients whose PreferredLocale may not be called.
package notifying

import (
	"context"

	"go.laravel.com/notification"

	"example.com/app/event/locale/users"
)

const to = users.Address("a@example.com")

var (
	contextual = []users.Contextual{{Address: to}}
	named      = []*users.Named{{Address: to}}
	pointed    = []users.Pointed{{Address: to}}
)

// Unasked notify a recipient whose method is never called.
var Unasked = []func(context.Context) error{
	func(ctx context.Context) error {
		return notification.Send(ctx, users.Note[users.Failing]{}, users.Failing{Address: to}) // want "of users\\.Failing, since it has another signature.*"
	},
	func(ctx context.Context) error {
		return notification.SendAll(ctx, users.Note[*users.Contextual]{}, contextual) // want "of users\\.Contextual, since it has another signature.*"
	},
	func(ctx context.Context) error {
		return notification.Queue(ctx, users.Note[*users.Named]{}, named...) // want "of users\\.Named, since it has another signature.*"
	},
	func(ctx context.Context) error {
		var n notification.Notifier

		return n.Send(ctx, users.Note[users.Embedded]{}, users.Embedded{Contextual: users.Contextual{Address: to}}) // want "of users\\.Embedded, since it has another signature.*"
	},
	func(ctx context.Context) error {
		return notification.QueueAll(ctx, users.Note[*users.Pointed]{}, pointed) // want "of users\\.Pointed, since it has another signature.*"
	},
	func(ctx context.Context) error {
		return notification.Send[users.Expressed](ctx, users.Note[users.Expressed]{}, users.Expressed{Address: to}) // want "of users\\.Expressed, since it has another signature.*"
	},
}

// Chosen notifies in a language that the chain chooses.
func Chosen(ctx context.Context, user users.Embedded) error {
	return notification.Locale("es").Send(ctx, users.Note[users.Embedded]{}, user)
}

// Forwarded notifies with the results of another call, which the analyzer doesn't
// follow.
func Forwarded() error { return notification.Send(forward()) }

func forward() (context.Context, users.Note[users.Embedded], users.Embedded) {
	return context.Background(), users.Note[users.Embedded]{}, users.Embedded{}
}

// Lists sends to a list of any type that a slice of users.Contextual has, which is
// read at no call.
func Lists[S ~[]users.Contextual](ctx context.Context, list S) error {
	return notification.SendAll[users.Contextual](ctx, users.Note[*users.Contextual]{}, list)
}

// Written are calls that write their type arguments, and whose language may be chosen.
func Written(ctx context.Context, n *notification.Notifier) {
	_ = notification.Locale("es").Send(ctx, users.Note[users.Picked]{}, users.Picked{})
	_ = (*notification.Notifier).Send[users.Picked](n, ctx, users.Note[users.Picked]{}, users.Picked{})
	_ = n.Send(ctx, users.Note[users.Picked]{}, users.Picked{})
	_ = notifier().Send(ctx, users.Note[users.Picked]{}, users.Picked{})
}

func notifier() *notification.Notifier { return notification.Locale("es") }

// Held notifies in the language that a variable's notifier has.
var Held = []func(context.Context) error{
	func(ctx context.Context) error {
		spanish := notification.Locale("es")

		return spanish.Send(ctx, users.Note[users.Sought]{}, users.Sought{Address: to})
	},
	func(ctx context.Context) error {
		var n notification.Notifier
		n = *notification.Locale("es")

		return n.Send(ctx, users.Note[users.Sought]{}, users.Sought{Address: to})
	},
	func(ctx context.Context) error {
		return notifier().Send(ctx, users.Note[users.Sought]{}, users.Sought{Address: to})
	},
}
