// Package mails holds emails that other packages queue.
package mails

import (
	"context"
	"time"

	"go.laravel.com/mail"
)

// A Track is a transport option.
type Track struct{ Wait time.Duration }

// TransportOption names the option.
func (Track) TransportOption() string { return "track" }

// A Topic is one that encodes.
type Topic struct{ ID string }

// TransportOption names the option.
func (Topic) TransportOption() string { return "topic" }

// A Custom holds any data.
type Custom struct{ Data map[string]any }

// TransportOption names the option.
func (Custom) TransportOption() string { return "custom" }

// A Welcome has an option that can't be encoded, in two languages.
type Welcome struct{ Locale string }

// Build makes the email.
func (w Welcome) Build(context.Context) mail.Message {
	if w.Locale == "ja" {
		return mail.Message{Subject: "ja", Text: "a", Options: []mail.TransportOption{Topic{"a"}, &Track{}}}
	}
	_ = func() mail.Message { return mail.Message{} }

	return mail.Message{Subject: "en", Text: "a", Options: []mail.TransportOption{Track{}}}
}

// An Invoice has one in a pointer, as a generic type may.
type Invoice[T any] struct{}

// Build makes the email.
func (*Invoice[T]) Build(context.Context) mail.Message {
	return mail.Message{Subject: "a", Text: "a", Options: []mail.TransportOption{0: Track{}}}
}

// A Digest has the option in one of two emails.
type Digest struct{ Tracked bool }

// Build makes the email.
func (d Digest) Build(context.Context) mail.Message {
	if d.Tracked {
		return mail.Message{Subject: "a", Text: "a", Options: []mail.TransportOption{Track{}}}
	}

	return mail.Message{Subject: "a", Text: "a", Options: []mail.TransportOption{Topic{"a"}}}
}

// A Named returns what a variable holds.
type Named struct{}

// Build makes the email.
func (Named) Build(context.Context) (message mail.Message) {
	message = mail.Message{Options: []mail.TransportOption{Track{}}}
	message.Options = nil

	return
}

// A Deferred changes its email after the return.
type Deferred struct{}

// Build makes the email.
func (Deferred) Build(context.Context) (message mail.Message) {
	defer func() { message.Options = nil }()

	return mail.Message{Subject: "a", Text: "a", Options: []mail.TransportOption{Track{}}}
}

// A Logged has a deferred call, which can't change a result without a name.
type Logged struct{}

// Build makes the email.
func (Logged) Build(context.Context) mail.Message {
	defer func() {}()

	return mail.Message{Subject: "a", Text: "a", Options: []mail.TransportOption{Track{}}}
}

// A Titled has a result with a name, and nothing that changes it.
type Titled struct{}

// Build makes the email.
func (Titled) Build(context.Context) (message mail.Message) {
	return mail.Message{Subject: "a", Text: "a", Options: []mail.TransportOption{Track{}}}
}

// A Builder isn't an email.
type Builder struct{}

// Build builds.
func (Builder) Build() mail.Message {
	return mail.Message{Options: []mail.TransportOption{Track{}}}
}

// Build is no method.
func Build(context.Context) mail.Message {
	return mail.Message{Options: []mail.TransportOption{Track{}}}
}

// A Wrapped gives what another one builds.
type Wrapped struct{ Welcome }

// Build clears the options.
func (w Wrapped) Build(ctx context.Context) mail.Message {
	message := w.Welcome.Build(ctx)
	message.Options = nil

	return message
}
