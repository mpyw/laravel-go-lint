// Package decorated holds an email that another mailable changes before it is sent.
package decorated

import (
	"context"
	"errors"

	"go.laravel.com/mail"
)

// Welcome has an HTML beside its View.
type Welcome struct{}

func (Welcome) Build(context.Context) mail.Message {
	return mail.Message{From: mail.Addr("a@example.com"), Subject: "s", View: "mails.shipped", HTML: "<p>html</p>"}
}

// Goodbye is a Mailable that a function gives.
func Goodbye() mail.Mailable {
	return mail.Message{From: mail.Addr("a@example.com"), Subject: "s", View: "mails.shipped", HTML: "<p>html</p>"}
}

// Fallback sends the HTML of any mailable, and not its View.
type Fallback struct{ mail.Mailable }

func (f Fallback) Build(ctx context.Context) mail.Message {
	message := f.Mailable.Build(ctx)
	message.View = ""

	return message
}

// Send sends both emails, which Fallback may be given too.
func Send(ctx context.Context) error {
	return errors.Join(mail.Send(ctx, Welcome{}), mail.Send(ctx, Goodbye()), mail.Send(ctx, Fallback{Goodbye()}))
}
