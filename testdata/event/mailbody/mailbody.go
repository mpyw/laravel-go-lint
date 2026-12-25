// Package mailbody holds the emails with a body that is never sent.
package mailbody

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/mail"
	"go.laravel.com/notification"
)

// The bodies that the emails of this package give. The views of the oracle render "view"
// for a View, and "text view" for a TextView.
const (
	view     = "mails.shipped"
	textView = "mails.shipped"
	html     = "<p>html</p>"
	text     = "text"
	empty    = ""
)

var (
	draft  = "<p>draft</p>"
	chosen string
)

// Welcome is a mailable with an HTML beside its View.
type Welcome struct{}

func (Welcome) Build(context.Context) mail.Message {
	return mail.Message{From: mail.Addr("a@example.com"), Subject: "s", View: view, HTML: html} // want `this HTML is never sent, since View is set, and what the view renders replaces it: remove HTML, or View`
}

// Receipt has a TextView beside its Text.
type Receipt struct{ Number int }

func (r Receipt) Build(context.Context) mail.Message {
	return (mail.Message{
		From:     mail.Addr("a@example.com"),
		Subject:  "s",
		Text:     fmt.Sprintf("Receipt %d", r.Number),
		TextView: textView, // want `this TextView is never rendered, since Text is set, and is the plain-text body already: remove TextView, or Text`
	})
}

// Quoted is a Mailable that a function gives.
func Quoted(name string) mail.Mailable {
	return mail.Message{From: mail.Addr("a@example.com"), Subject: "s", Text: "Hello, " + name, TextView: textView} // want `this TextView is never rendered`
}

// Drafted has an HTML that may hold something.
func Drafted() mail.Mailable {
	return mail.Message{From: mail.Addr("a@example.com"), Subject: "s", View: view, HTML: draft} // want `this HTML is never sent`
}

// Sent gives a literal to the framework.
func Sent(ctx context.Context) error {
	return mail.To(mail.Addr("b@example.com")).Send(ctx, mail.Message{From: mail.Addr("a@example.com"), Subject: "s", View: view, HTML: html}) // want `this HTML is never sent`
}

// Send gives the framework the emails of this package, whose bodies nothing can change then.
func Send(ctx context.Context) error {
	to := mail.To(mail.Addr("b@example.com"))

	return errors.Join(
		to.Send(ctx, Welcome{}), to.Send(ctx, (Receipt{Number: 7})), to.Queue(ctx, Quoted("Ann")), mail.Send(ctx, Drafted()),
		to.Send(ctx, Chosen{}), to.Send(ctx, Either{}), to.Send(ctx, Blank()), to.Send(ctx, Formatted()), to.Send(ctx, Trimmed()),
		to.Send(ctx, Base{}), to.Send(ctx, &Plain{}), to.Send(ctx, Changed{}), to.Send(ctx, Raw()), to.Send(ctx, Given()),
		to.Send(ctx, Mailable()),
	)
}

// Paid is a notification whose email has an HTML beside its View.
type Paid struct{}

func (Paid) Messages(context.Context, mail.Address) (notification.Messages, error) {
	return notification.Messages{
		Mail: mail.Message{From: mail.Addr("a@example.com"), Subject: "s", View: view, HTML: html}, // want `this HTML is never sent`
	}, nil
}

// The emails below have no report.

// Chosen falls back on the view's text when it has no Text of its own.
type Chosen struct{}

func (Chosen) Build(context.Context) mail.Message {
	return mail.Message{From: mail.Addr("a@example.com"), Subject: "s", Text: chosen, TextView: textView}
}

// Either has an HTML that a view doesn't replace, since its View may be empty.
type Either struct{}

func (Either) Build(context.Context) mail.Message {
	return mail.Message{From: mail.Addr("a@example.com"), Subject: "s", View: chosen, HTML: html}
}

// Blank writes the bodies that hold nothing.
func Blank() mail.Mailable {
	return mail.Message{From: mail.Addr("a@example.com"), Subject: "s", View: view, HTML: empty, Text: text, TextView: ""}
}

// Formatted has a Text that may be empty.
func Formatted() mail.Mailable {
	return mail.Message{From: mail.Addr("a@example.com"), Subject: "s", Text: fmt.Sprintf("%s", chosen), TextView: textView}
}

// Trimmed has a Text that may be empty.
func Trimmed() mail.Mailable {
	return mail.Message{From: mail.Addr("a@example.com"), Subject: "s", Text: trim(chosen), TextView: textView}
}

func trim(s string) string { return s }

// Base is built by another mailable, which removes its View before it is sent.
type Base struct{}

func (Base) Build(context.Context) mail.Message {
	return mail.Message{From: mail.Addr("a@example.com"), Subject: "s", View: view, HTML: html}
}

// Plain sends the HTML of Base.
type Plain struct{ Base }

func (p Plain) Build(ctx context.Context) mail.Message {
	message := p.Base.Build(ctx)
	message.View = ""

	return message
}

// A Builder has a Build of another signature, so it is no mail.Mailable, and what calls it
// may change its message.
type Builder struct{}

func (Builder) Build(string) mail.Message {
	return mail.Message{From: mail.Addr("a@example.com"), Subject: "s", View: view, HTML: html}
}

// A Maker takes no context.
type Maker struct{}

func (Maker) Build() mail.Message {
	return mail.Message{From: mail.Addr("a@example.com"), Subject: "s", View: view, HTML: html}
}

// A Boxer gives any value.
type Boxer struct{}

func (Boxer) Build(context.Context) any {
	return mail.Message{From: mail.Addr("a@example.com"), Subject: "s", View: view, HTML: html}
}

// Build is a function, not a method.
func Build(context.Context) mail.Message {
	return mail.Message{From: mail.Addr("a@example.com"), Subject: "s", View: view, HTML: html}
}

// Changed changes its message before it gives it.
type Changed struct{}

func (Changed) Build(context.Context) mail.Message {
	message := mail.Message{From: mail.Addr("a@example.com"), Subject: "s", View: view, HTML: html}
	message.View = ""

	return message
}

// Raw makes a message that its caller may change.
func Raw() mail.Message {
	return mail.Message{View: view, HTML: html}
}

// Given gives a literal to a function of the application.
func Given() mail.Mailable {
	return keep(mail.Message{From: mail.Addr("a@example.com"), Subject: "s", View: view, HTML: html})
}

func keep(message mail.Mailable) mail.Mailable { return message }

// Stored keeps a literal.
func Stored() []mail.Mailable {
	return []mail.Mailable{mail.Message{View: view, HTML: html}}
}

// An envelope has a Mail of its own.
type envelope struct{ Mail mail.Mailable }

// Enveloped keeps a literal in a struct of the application.
func Enveloped() envelope {
	return envelope{Mail: mail.Message{View: view, HTML: html}}
}

// Draft is a method of a mailable that isn't Build.
func (Welcome) Draft(context.Context) mail.Message {
	return mail.Message{View: view, HTML: html}
}

// Checked returns a Mailable with an error.
func Checked() (mail.Mailable, error) {
	return mail.Message{View: view, HTML: html}, nil
}

// Keyed keeps literals in a map, and in another field.
func Keyed() ([]mail.Mailable, map[string]mail.Mailable) {
	stored := struct{ Kept mail.Mailable }{Kept: mail.Message{View: view, HTML: html}}

	return []mail.Mailable{stored.Kept}, map[string]mail.Mailable{"Mail": mail.Message{View: view, HTML: html}}
}

// Converted gives a literal to a conversion.
func Converted() []any {
	return []any{mail.Mailable(mail.Message{View: view, HTML: html})}
}

// Literal returns a message from a function literal that isn't a Mailable.
var Literal = func() mail.Message {
	return mail.Message{View: view, HTML: html}
}

// Mailable is a function literal that gives a Mailable, whose callers aren't known.
var Mailable = func() mail.Mailable {
	return mail.Message{View: view, HTML: html}
}

// Pair returns two results.
func Pair() (mail.Message, error) {
	return mail.Message{View: view, HTML: html}, nil
}

// Use gives the mailables that no case runs.
var Use = []any{Welcome{}, Receipt{}, Chosen{}, Either{}, Plain{}, Changed{}, Paid{}}
