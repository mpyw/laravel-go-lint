// Package loosely sends an email that calls the PreferredLocale method of its recipient
// through an interface with a type parameter.
package loosely

import (
	"context"

	"go.laravel.com/mail"

	"example.com/app/event/locale/noted/loose"
	"example.com/app/event/locale/users"
)

// Told is sent in the language of its recipient.
var Told = []func(context.Context) error{
	func(ctx context.Context) error {
		user := users.Unheard{Address: "a@example.com"}

		return mail.To(user).Send(ctx, loose.Welcome[users.Locale]{User: user})
	},
}
