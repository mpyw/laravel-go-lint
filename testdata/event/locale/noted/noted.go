// Package noted holds notifications and emails that call the PreferredLocale method of
// their recipient, and set the language themselves.
package noted

import (
	"context"

	"go.laravel.com/lang"
	"go.laravel.com/mail"
	"go.laravel.com/notification"

	"example.com/app/event/locale/noted/deep"
	"example.com/app/event/locale/users"
)

// Shipped is a notification in the language of its notifiable.
type Shipped struct{}

// Messages builds the email.
func (Shipped) Messages(ctx context.Context, user users.Noted) (notification.Messages, error) {
	ctx = lang.WithLocale(ctx, string(user.PreferredLocale()))

	return notification.Messages{Mail: users.Greeting{}.Build(ctx)}, nil
}

// Welcome is an email in the language of User.
type Welcome struct{ User users.Welcomed }

// Build builds the email.
func (w Welcome) Build(ctx context.Context) mail.Message {
	return users.Greeting{}.Build(lang.WithLocale(ctx, string(w.User.PreferredLocale())))
}

// Regional is an email that calls the method through an interface.
type Regional struct {
	User interface{ PreferredLocale(string) users.Locale }
}

// Build builds the email.
func (r Regional) Build(ctx context.Context) mail.Message {
	return users.Greeting{}.Build(lang.WithLocale(ctx, string(r.User.PreferredLocale(""))))
}

// Valued is an email that calls the method as a value.
type Valued struct{ User users.Valued }

// Build builds the email.
func (v Valued) Build(ctx context.Context) mail.Message {
	preferred := v.User.PreferredLocale

	return users.Greeting{}.Build(lang.WithLocale(ctx, string(preferred())))
}

// Deep is an email whose language another package chooses.
type Deep struct{ User users.Deep }

// Build builds the email.
func (d Deep) Build(ctx context.Context) mail.Message {
	return users.Greeting{}.Build(deep.Localize(ctx, d.User))
}
