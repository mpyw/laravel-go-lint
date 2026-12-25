// Package outbox sends the emails of another package as they are.
package outbox

import (
	"context"
	"errors"

	"go.laravel.com/mail"
	"go.laravel.com/notification"

	"example.com/app/event/mailbody/mails"
)

// Welcome sends the email of a type.
func Welcome(ctx context.Context) error {
	return mail.To(mail.Addr("b@example.com")).Send(ctx, mails.Welcome{}) // want `^the HTML of this email is never sent, since View is set, and what the view renders replaces it: remove HTML, or View, in mails.Welcome.Build$`
}

// Goodbye sends the email that a function gives.
func Goodbye(ctx context.Context) error {
	return mail.To(mail.Addr("b@example.com")).Send(ctx, mails.Goodbye()) // want `^the TextView of this email is never rendered, since Text is set, and is the plain-text body already: remove TextView, or Text, in mails.Goodbye$`
}

// Embedding has the Build of mails.Invoice.
type Embedding struct{ *mails.Invoice }

// Billed is a notification whose email is that of a type.
type Billed struct{}

func (Billed) Messages(context.Context, mail.Address) (notification.Messages, error) {
	return notification.Messages{Mail: Embedding{new(mails.Invoice)}}, nil // want `^the HTML of this email is never sent, since View is set, and what the view renders replaces it: remove HTML, or View, in mails.Invoice.Build$`
}

// Again sends an email that has a report already, one with a single body, one whose HTML
// its own package sends, and those whose type isn't known.
func Again(ctx context.Context, given mail.Mailable, make func() mail.Mailable) error {
	to := mail.To(mail.Addr("b@example.com"))
	welcome := mails.Welcome{Locale: "ja"}

	return errors.Join(to.Send(ctx, welcome), to.Send(ctx, mails.Right{}), to.Send(ctx, mails.Base{}), to.Send(ctx, given), to.Send(ctx, make()))
}
