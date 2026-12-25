// Package plain sends the HTML of an email of another package, and not its View.
package plain

import (
	"context"

	"go.laravel.com/mail"

	"example.com/app/event/mailbody/mails"
)

// Welcome clears the View of mails.Welcome.
type Welcome struct{ mails.Welcome }

func (w Welcome) Build(ctx context.Context) mail.Message {
	message := w.Welcome.Build(ctx)
	message.View = ""

	return message
}

// Send sends the changed email, and the one that it changes.
func Send(ctx context.Context) error {
	if err := mail.To(mail.Addr("b@example.com")).Send(ctx, mails.Welcome{}); err != nil {
		return err
	}

	return mail.To(mail.Addr("b@example.com")).Send(ctx, Welcome{})
}
