package mailed

import (
	"context"

	"go.laravel.com/mail"

	"example.com/app/json/mailed/mails"
)

// A local is an email of this package.
type local struct{}

func (local) Build(context.Context) mail.Message {
	return mail.Message{Options: []mail.TransportOption{mails.Track{}}}
}

func options() []mail.TransportOption { return nil }

// Unsure are emails that may be encoded, or whose mistake isn't read.
func Unsure(ctx context.Context, m *mail.Mailer, mailable mail.Mailable, option mail.TransportOption, email *mail.Email) {
	_ = mail.Queue(ctx, mailable)
	_ = mail.Queue(ctx, mails.Named{})
	_ = mail.Queue(ctx, mail.Message{Options: options()})
	_ = mail.Queue(ctx, mail.Message{Options: []mail.TransportOption{option}})
	_ = m.QueueEmail(ctx, email)
	_ = m.QueueEmail(ctx, &mail.Email{})
	_ = m.SendEmail(ctx, &mail.Email{Options: []mail.TransportOption{mails.Track{}}})
	message := mail.Message{Options: []mail.TransportOption{mails.Track{}}}
	message.Options = nil
	_ = mail.Queue(ctx, message)

	_ = mail.Queue(ctx, local{})                            // want `every queued mailed\.local with the option mails\.Track fails, since`
	_ = mail.Queue(ctx, &mails.Welcome{})                   // want `every queued mails\.Welcome with the option \*mails\.Track fails, since`
	_ = (*mail.Mailer).Queue(m, ctx, &mails.Invoice[int]{}) // want `every queued email with the option mails\.Track fails, since`
}
