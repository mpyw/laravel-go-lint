// Package mails holds emails that it doesn't send itself. Other packages do, or wrap them
// first.
package mails

import (
	"context"

	"go.laravel.com/mail"
)

// Welcome has an HTML beside its View, in two languages.
type Welcome struct{ Locale string }

func (w Welcome) Build(context.Context) mail.Message {
	if w.Locale == "ja" {
		return mail.Message{From: mail.Addr("a@example.com"), Subject: "s", View: "mails.shipped", HTML: "<p>html</p>"}
	}

	return mail.Message{From: mail.Addr("a@example.com"), Subject: "s", View: "mails.shipped", HTML: "<p>html</p>"}
}

// Goodbye is a Mailable that a function gives, with a TextView beside its Text.
func Goodbye() mail.Mailable {
	return mail.Message{From: mail.Addr("a@example.com"), Subject: "s", Text: "text", TextView: "mails.shipped"}
}

// Invoice has an HTML beside its View, which another package sends.
type Invoice struct{}

func (*Invoice) Build(context.Context) mail.Message {
	return mail.Message{From: mail.Addr("a@example.com"), Subject: "s", View: "mails.shipped", HTML: "<p>html</p>"}
}

// Base has an HTML beside its View, which Plain sends.
type Base struct{}

func (Base) Build(context.Context) mail.Message {
	return mail.Message{From: mail.Addr("a@example.com"), Subject: "s", View: "mails.shipped", HTML: "<p>html</p>"}
}

// Plain clears the View of Base.
type Plain struct{ Base }

func (p Plain) Build(ctx context.Context) mail.Message {
	message := p.Base.Build(ctx)
	message.View = ""

	return message
}

// Right has one body.
type Right struct{}

func (Right) Build(context.Context) mail.Message {
	return mail.Message{From: mail.Addr("a@example.com"), Subject: "s", View: "mails.shipped"}
}
