// Package loose calls PreferredLocale methods that return any type of text.
package loose

import (
	"context"

	"go.laravel.com/lang"
	"go.laravel.com/mail"

	"example.com/app/event/locale/users"
)

type preferrer[L ~string] interface{ PreferredLocale() L }

// A Welcome is an email in the language of User.
type Welcome[L ~string] struct{ User preferrer[L] }

// Build builds the email.
func (w Welcome[L]) Build(ctx context.Context) mail.Message {
	return users.Greeting{}.Build(lang.WithLocale(ctx, string(w.User.PreferredLocale())))
}
