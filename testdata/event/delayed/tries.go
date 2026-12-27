package delayed

import (
	"context"
	"time"

	"go.laravel.com/mail"
)

const once = 1

// Queued queue an email each. The first error is the last of one with a want, and each other
// one is tried again.
var Queued = []func(ctx context.Context) error{
	func(ctx context.Context) error {
		return mail.To(customer).Tries(1).Backoff(10*time.Second, time.Minute).Queue(ctx, welcome) // want `^this Backoff is never used, since this email has a single try: set Tries to 2 or more$`
	},
	func(ctx context.Context) error {
		return (mail.To(customer).OnQueue("default").Backoff)(soon).Delay(0).Tries(once).Queue(ctx, welcome) // want `^this Backoff is never used, since this email has a single try: set Tries to 2 or more$`
	},
	func(ctx context.Context) error {
		email, err := mail.To(customer).Render(ctx, welcome)
		if err != nil {
			return err
		}

		return mail.Use("broken").Backoff([]time.Duration{soon}...).Tries(5).Tries(-1).QueueEmail(ctx, email) // want `^this Backoff is never used, since this email has a single try: set Tries to 2 or more$`
	},

	func(ctx context.Context) error {
		return mail.To(customer).Tries(2).Backoff(10*time.Second, time.Minute).Queue(ctx, welcome)
	},
	func(ctx context.Context) error {
		return mail.To(customer).Tries(1).Backoff(soon).Tries(2).Queue(ctx, welcome)
	},
	func(ctx context.Context) error { return mail.To(customer).Backoff(soon).Queue(ctx, welcome) },
	func(ctx context.Context) error { return mail.To(customer).Tries(0).Backoff(soon).Queue(ctx, welcome) },
}

// single queues emails with a single try and no wait of their own, or with a mistake that
// isn't seen.
func single(ctx context.Context, tries int) error {
	mailer := mail.To(customer).Tries(1)
	for _, queue := range []func(context.Context, mail.Mailable) error{
		mailer.Backoff(soon).Queue,
		mail.To(customer).Tries(1).Queue,
	} {
		if err := queue(ctx, welcome); err != nil {
			return err
		}
	}
	if err := mailer.Backoff(soon).Queue(ctx, welcome); err != nil {
		return err
	}
	if err := mail.To(customer).Tries(tries).Backoff(soon).Queue(ctx, welcome); err != nil {
		return err
	}
	if err := mail.To(customer).Backoff(soon).Backoff().Tries(1).Queue(ctx, welcome); err != nil {
		return err
	}
	if err := mail.To(customer).Backoff([]time.Duration{}...).Tries(1).Queue(ctx, welcome); err != nil {
		return err
	}
	if err := (*mail.Mailer).Backoff(mail.To(customer)).Tries(1).Queue(ctx, welcome); err != nil {
		return err
	}

	return mail.To(customer).Tries(1).Queue(ctx, welcome)
}

var _ = single
