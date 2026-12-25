package users

import (
	"context"

	"go.laravel.com/lang"
	"go.laravel.com/mail"
	"go.laravel.com/notification"
)

// A Greeting is an email whose subject is the language that it is written in.
type Greeting struct{}

// Build builds the email.
func (Greeting) Build(ctx context.Context) mail.Message {
	return mail.Message{Subject: lang.Locale(ctx), Text: "Hello."}
}

// A Note is the same, as a notification.
type Note[N any] struct{}

// Messages builds the email.
func (Note[N]) Messages(ctx context.Context, _ N) (notification.Messages, error) {
	return notification.Messages{Mail: Greeting{}.Build(ctx)}, nil
}
