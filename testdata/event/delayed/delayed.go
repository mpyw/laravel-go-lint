// Package delayed sends messages that are given a delay or a queue.
package delayed

import (
	"context"
	"time"

	"go.laravel.com/mail"
	"go.laravel.com/notification"
	"go.laravel.com/sms"
)

// A Customer receives each message.
type Customer struct{ Email string }

// MailAddress is where the customer's email goes.
func (c Customer) MailAddress() mail.Address { return mail.Address{Email: c.Email} }

// Welcome is the notification of the cases.
type Welcome struct{}

// Messages builds an email.
func (Welcome) Messages(context.Context, *Customer) (notification.Messages, error) {
	return notification.Messages{Mail: welcome}, nil
}

const number = "+15555550123"

var (
	welcome  = mail.Message{Subject: "Welcome", Text: "Hello"}
	customer = &Customer{Email: "taylor@laravel.com"}
	soon     = 10 * time.Minute
)

// Cases send a message each. One with a want sends it at once, and the others queue
// it, but for those of Immediate.
var Cases = []func(ctx context.Context) error{
	func(ctx context.Context) error {
		return mail.To(customer).Delay(10*time.Minute).Send(ctx, welcome) // want `^Send sends this email at once, since only Queue reads Delay: call Queue$`
	},
	func(ctx context.Context) error {
		return mail.To(customer).OnQueue("mail").CC(customer).Delay(soon).Send(ctx, welcome) // want `^Send sends this email at once, since only Queue reads OnQueue and Delay: call Queue$`
	},
	func(ctx context.Context) error {
		email, err := mail.To(customer).Render(ctx, welcome)
		if err != nil {
			return err
		}

		return mail.Use("log").OnQueue("mail").SendEmail(ctx, email) // want `^SendEmail sends this email at once, since only QueueEmail reads OnQueue: call QueueEmail$`
	},
	func(ctx context.Context) error {
		return mail.To(customer).Tries(8).Backoff(10*time.Second, time.Minute).Send(ctx, welcome) // want `^Send sends this email at once, since only Queue reads Tries and Backoff: call Queue$`
	},
	func(ctx context.Context) error {
		return mail.To(customer).Backoff(0).Send(ctx, welcome) // want `^Send sends this email at once, since only Queue reads Backoff: call Queue$`
	},
	func(ctx context.Context) error {
		return notification.Delay(soon).Send(ctx, Welcome{}, customer) // want `^Send sends this notification at once, since only Queue reads Delay: call Queue$`
	},
	func(ctx context.Context) error {
		return (notification.OnQueue("notifications").OnConnection("sync")).SendAll(ctx, Welcome{}, []Customer{*customer}) // want `^SendAll sends this notification at once, since only QueueAll reads OnQueue and OnConnection: call QueueAll$`
	},
	dotted,
	func(ctx context.Context) error {
		return sms.To(number).OnConnection("sync").Send(ctx, "Hello") // want `^Send sends this text message at once, since only Queue reads OnConnection: call Queue$`
	},

	func(ctx context.Context) error { return mail.To(customer).Delay(soon).Queue(ctx, welcome) },
	func(ctx context.Context) error { return mail.To(customer).Tries(8).Backoff(soon).Queue(ctx, welcome) },
	func(ctx context.Context) error { return notification.OnQueue("low").Queue(ctx, Welcome{}, customer) },
	func(ctx context.Context) error { return sms.To(number).Delay(soon).Queue(ctx, "Hello") },
}

// Immediate send a message each at once, and are right to.
var Immediate = []func(ctx context.Context) error{
	func(ctx context.Context) error { return mail.To(customer).Send(ctx, welcome) },
	func(ctx context.Context) error { return mail.To(customer).Delay(0).OnQueue("").Send(ctx, welcome) },
	func(ctx context.Context) error { return mail.To(customer).Tries(0).Backoff().Send(ctx, welcome) },
	func(ctx context.Context) error { return notification.Send(ctx, Welcome{}, customer) },
	func(ctx context.Context) error { return sms.To(number).Send(ctx, "Hello") },
}

// unsure has mistakes that aren't seen, so the oracle doesn't run them.
func unsure(ctx context.Context, placed func(*mail.Mailer) *mail.Mailer) error {
	mailer := mail.To(customer).Delay(soon)
	if err := mailer.Send(ctx, welcome); err != nil {
		return err
	}
	if err := notification.Delay(soon).Send[*Customer](ctx, Welcome{}, customer); err != nil {
		return err
	}
	send := mail.To(customer).Delay(soon).Send
	if err := send(ctx, welcome); err != nil {
		return err
	}
	if err := (*mail.Mailer).Send(mail.To(customer).Delay(soon), ctx, welcome); err != nil {
		return err
	}

	return placed(mail.To(customer).Delay(soon)).Send(ctx, welcome)
}

var _ = unsure
