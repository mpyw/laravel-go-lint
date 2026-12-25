// Package told sends notifications and emails that call the PreferredLocale method of their
// recipient themselves.
package told

import (
	"context"

	"go.laravel.com/mail"
	"go.laravel.com/notification"

	"example.com/app/event/locale/noted"
	"example.com/app/event/locale/users"
)

const to = users.Address("a@example.com")

// Told are sent in the language of their recipient, but for the one that doesn't ask.
var Told = []func(context.Context) error{
	func(ctx context.Context) error {
		return notification.Send(ctx, noted.Shipped{}, users.Noted{Address: to})
	},
	func(ctx context.Context) error {
		user := users.Welcomed{Address: to}

		return mail.To(user).Send(ctx, noted.Welcome{User: user})
	},
	func(ctx context.Context) error {
		user := users.Heard{Address: to}

		return mail.To(user).Send(ctx, noted.Regional{User: user})
	},
	func(ctx context.Context) error {
		user := users.Valued{Address: to}

		return mail.To(user).Send(ctx, noted.Valued{User: user})
	},
	func(ctx context.Context) error {
		user := users.Deep{Address: to}

		return mail.To(user).Send(ctx, noted.Deep{User: user})
	},
	func(ctx context.Context) error {
		return mail.To(users.Unheard{Address: to}).Send(ctx, users.Greeting{}) // want "of users\\.Unheard, since it has another signature.*"
	},
}
