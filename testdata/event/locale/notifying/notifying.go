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
}

// Chosen notifies in a language that the chain chooses.
func Chosen(ctx context.Context, user users.Embedded) error {
	return notification.Locale("es").Send(ctx, users.Note[users.Embedded]{}, user)
}
