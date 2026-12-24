package channel

import (
	"context"
	"errors"

	"go.laravel.com/mail"
	"go.laravel.com/notification"
	"go.laravel.com/slack"
	"go.laravel.com/sms"
)

// The notifications of this file have no report, since the analyzer isn't sure of
// them. The framework panics on some. The oracle doesn't send them.

// Alert is a message of the application's own.
type Alert struct{ Text string }

func written() mail.Mailable { return nil }

func adjust(*notification.Messages) {}

func pick(messages notification.Messages) notification.Messages { return messages }

func drop([]any, ...any) []any { return nil }

func two() (notification.Messages, error) { return notification.Messages{}, nil }

// ToAnyone is for a notifiable of any type.
type ToAnyone struct{}

// Messages builds messages that only some types can receive.
func (ToAnyone) Messages(context.Context, any) (notification.Messages, error) {
	return notification.Messages{Mail: Receipt{Number: "1"}, Channels: []any{sms.Text{Body: "Hi"}}}, nil
}

// Digest is for a pointer to any type.
type Digest[U any] struct{}

// Messages builds an email that only some types can receive.
func (Digest[U]) Messages(context.Context, *U) (notification.Messages, error) {
	return notification.Messages{Mail: Receipt{Number: "1"}}, nil
}

// Box is a generic notifiable.
type Box[T any] struct{ Value T }

// ToBox is for a type whose text in a panic isn't known.
type ToBox struct{}

// Messages builds an email that the type can't receive.
func (ToBox) Messages(context.Context, Box[struct{ ID int64 }]) (notification.Messages, error) {
	return notification.Messages{Mail: Receipt{Number: "1"}}, nil
}

// Written has an email that may be nil.
type Written struct{}

// Messages builds the email.
func (Written) Messages(context.Context, *User) (notification.Messages, error) {
	return notification.Messages{Mail: written()}, nil
}

// Typed has an email of a type parameter.
type Typed[M mail.Mailable] struct{ Email M }

// Messages builds the email.
func (n Typed[M]) Messages(context.Context, *User) (notification.Messages, error) {
	return notification.Messages{Mail: n.Email}, nil
}

// Listed has messages in a variable of a list.
type Listed struct{}

// Messages builds the messages.
func (Listed) Messages(context.Context, *User) (notification.Messages, error) {
	channels := []any{sms.Text{Body: "Hi"}}
	messages := notification.Messages{Channels: channels}
	messages.Channels = append(messages.Channels, channels...)

	return messages, nil
}

// Appended has messages that start from another list.
type Appended struct{}

// Messages builds the messages.
func (Appended) Messages(context.Context, *User) (notification.Messages, error) {
	messages := notification.Messages{Channels: []any{sms.Text{Body: "Hi"}}}
	messages.Channels = append([]any{}, slack.Message{Text: "Hi"})

	return messages, nil
}

// Filtered gives its list to a function that isn't append.
type Filtered struct{}

// Messages builds the messages.
func (Filtered) Messages(context.Context, *User) (notification.Messages, error) {
	messages := notification.Messages{}
	messages.Channels = drop(messages.Channels, sms.Text{Body: "Hi"})

	return messages, nil
}

// Custom has messages that the application may have a channel for.
type Custom struct{ Message any }

// Messages builds the messages.
func (n Custom) Messages(context.Context, *User) (notification.Messages, error) {
	return notification.Messages{Channels: []any{Alert{Text: "Hi"}, &Alert{}, mail.Message{Subject: "Hi"}, "Hi", n.Message}}, nil
}

// Failed gives an error with its messages, which drops them.
type Failed struct{}

// Messages fails.
func (Failed) Messages(_ context.Context, user *User) (notification.Messages, error) {
	messages := notification.Messages{Mail: Receipt{Number: "1"}}
	if user.ID == 1 {
		return messages, errors.New("the user is gone")
	}

	return notification.Messages{Mail: Receipt{Number: "1"}}, errors.New("the user is gone")
}

// Handed gives its messages to another function, which may change them.
type Handed struct{}

// Messages builds the messages.
func (Handed) Messages(context.Context, *User) (notification.Messages, error) {
	messages := notification.Messages{Mail: Receipt{Number: "1"}}
	adjust(&messages)

	return messages, nil
}

// Picked returns what another function makes of its messages.
type Picked struct{}

// Messages builds the messages.
func (Picked) Messages(context.Context, *User) (notification.Messages, error) {
	return pick(notification.Messages{Mail: Receipt{Number: "1"}}), nil
}

// Forwarded returns what another function gives.
type Forwarded struct{}

// Messages builds the messages.
func (Forwarded) Messages(context.Context, *User) (notification.Messages, error) {
	return two()
}

// Later changes its messages in a function that runs last.
type Later struct{}

// Messages builds the messages.
func (Later) Messages(context.Context, *User) (messages notification.Messages, err error) {
	messages.Mail = Receipt{Number: "1"}
	defer func() { messages.Mail = nil }()

	return messages, nil
}

// Nested returns messages from a function in it, which isn't the method's return.
type Nested struct{}

// Messages builds the messages.
func (Nested) Messages(context.Context, *User) (notification.Messages, error) {
	build := func() (notification.Messages, error) {
		return notification.Messages{Mail: Receipt{Number: "1"}}, nil
	}
	messages, err := build()
	messages.Mail = nil

	return messages, err
}

// Unreturned sets a field once its messages are returned.
type Unreturned struct{}

// Messages builds the messages.
func (Unreturned) Messages(_ context.Context, user *User) (notification.Messages, error) {
	messages, err := two()
	if user.ID == 1 {
		return messages, nil
	}
	messages.Mail = Receipt{Number: "1"}

	return messages, err
}

// Halted sets an email that no return follows.
type Halted struct{}

// Messages builds an email, and panics.
func (Halted) Messages(_ context.Context, user *User) (notification.Messages, error) {
	messages := notification.Messages{}
	if user.ID == 1 {
		return messages, nil
	}
	messages.Mail = Receipt{Number: "1"}
	panic("the user has no ID")
}

// Inner builds an email that Wrapper sends to another type.
type Inner[T any] struct{ Value T }

// Messages builds the email.
func (Inner[T]) Messages(context.Context, *User) (notification.Messages, error) {
	return notification.Messages{Mail: Receipt{Number: "1"}}, nil
}

// Branched replaces its email in a branch that comes later in the source. It has no
// report on the first, though each branch panics.
type Branched struct{}

// Messages builds an email.
func (Branched) Messages(_ context.Context, user *User) (notification.Messages, error) {
	messages := notification.Messages{Mail: Receipt{Number: "1"}}
	if user.ID == 1 {
		messages.Mail = written()
	}

	return messages, nil
}

// Wrapper sends the messages of Inner to a Member.
type Wrapper struct{ User *User }

// Messages builds the messages of Inner.
func (w Wrapper) Messages(ctx context.Context, _ *Member) (notification.Messages, error) {
	return Inner[int]{}.Messages(ctx, w.User)
}

// Variadic isn't a notification, since it takes many users.
type Variadic struct{}

// Messages builds an email.
func (Variadic) Messages(context.Context, ...*User) (notification.Messages, error) {
	return notification.Messages{Mail: Receipt{Number: "1"}}, nil
}

// Old has the method of Laravel Go 0.3, which took no context.
type Old struct{}

// Messages builds an email.
func (Old) Messages(*User) (notification.Messages, error) {
	return notification.Messages{Mail: Receipt{Number: "1"}}, nil
}

// Queued isn't a notification either: its first parameter is no context.
type Queued struct{}

// Messages builds an email.
func (Queued) Messages(string, *User) (notification.Messages, error) {
	return notification.Messages{Mail: Receipt{Number: "1"}}, nil
}

// Drafts looks like a notification.Messages.
type Drafts struct{ Mail mail.Mailable }

// Drafted isn't one, since its method returns Drafts.
type Drafted struct{}

// Messages builds an email.
func (Drafted) Messages(context.Context, *User) (Drafts, error) {
	return Drafts{Mail: Receipt{Number: "1"}}, nil
}

// Loose isn't one, since its method's second result isn't an error.
type Loose struct{}

// Messages builds an email.
func (Loose) Messages(context.Context, *User) (notification.Messages, any) {
	return notification.Messages{Mail: Receipt{Number: "1"}}, nil
}

// Preview isn't one, since its method has another name.
type Preview struct{}

// Build builds an email.
func (Preview) Build(context.Context, *User) (notification.Messages, error) {
	return notification.Messages{Mail: Receipt{Number: "1"}}, nil
}

// Messages isn't a method.
func Messages(context.Context, *User) (notification.Messages, error) {
	return notification.Messages{Mail: Receipt{Number: "1"}}, nil
}
