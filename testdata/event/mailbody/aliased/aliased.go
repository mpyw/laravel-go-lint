// Package aliased changes a body in the Build method of a mailable, where a context has
// another name.
package aliased

import (
	"context"

	"go.laravel.com/mail"
)

// Context is a context.
type Context = context.Context

// Base has two bodies, of which only its wrapper leaves one.
type Base struct{}

// Build gives both.
func (Base) Build(Context) mail.Message {
	return mail.Message{Subject: "Welcome", HTML: "<p>Welcome</p>", View: "mail/welcome"}
}

// Welcome takes the view out.
type Welcome struct{ Base }

// Build calls that of Base.
func (w Welcome) Build(ctx Context) mail.Message {
	message := w.Base.Build(ctx)
	message.View = ""

	return message
}

// Send sends both. The package builds the first itself too, so its bodies have no report.
func Send(ctx context.Context) error {
	to := mail.To(mail.Addr("b@example.com"))
	if err := to.Send(ctx, Base{}); err != nil {
		return err
	}

	return to.Send(ctx, Welcome{})
}
