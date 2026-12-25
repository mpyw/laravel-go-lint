// Package sending sends to recipients whose PreferredLocale may not be called.
package sending

import (
	"context"

	"go.laravel.com/mail"

	"example.com/app/event/locale/users"
)

// Local is a type of the package.
type Local struct{ users.Address }

// PreferredLocale is never called.
func (Local) PreferredLocale(context.Context) string { return "es" }

// Mine calls its method here.
type Mine struct{ users.Address }

// PreferredLocale is one that the package calls.
func (Mine) PreferredLocale(context.Context, bool) string { return "es" }

// Greet calls the method of Mine.
func Greet(ctx context.Context) string { return Mine{}.PreferredLocale(ctx, true) }

const to = users.Address("a@example.com")

// Unasked send an email whose recipient has a method that is never called.
var Unasked = []func(context.Context) error{
	func(ctx context.Context) error {
		return mail.To(users.Contextual{Address: to}).Send(ctx, users.Greeting{}) // want "the framework never calls the PreferredLocale method of users\\.Contextual, since it has another signature, so an email or a notification to it is in the sender's language: declare it as PreferredLocale\\(\\) string"
	},
	func(ctx context.Context) error {
		return mail.To(&users.Pointed{Address: to}).Send(ctx, users.Greeting{}) // want "of users\\.Pointed, since it has another signature, so an email or a notification to it is in the sender's language: declare it as PreferredLocale\\(\\) string"
	},
	func(ctx context.Context) error {
		return mail.To(&users.Named{Address: to}).Send(ctx, users.Greeting{}) // want "the framework never calls the PreferredLocale method of users\\.Named, since it has another signature.*: declare it as PreferredLocale\\(\\) string"
	},
	func(ctx context.Context) error {
		return mail.To(users.Failing{Address: to}).Send(ctx, users.Greeting{}) // want "the framework never calls the PreferredLocale method of users\\.Failing, since it has another signature.*"
	},
	func(ctx context.Context) error {
		var m mail.Mailer

		return m.To(users.Embedded{Contextual: users.Contextual{Address: to}}).Send(ctx, users.Greeting{}) // want "the framework never calls the PreferredLocale method of users\\.Embedded, since it has another signature.*: declare the PreferredLocale method of users\\.Contextual as PreferredLocale\\(\\) string"
	},
	func(ctx context.Context) error {
		return mail.To(Local{Address: to}).Send(ctx, users.Greeting{}) // want "the framework never calls the PreferredLocale method of sending\\.Local, since it has another signature.*"
	},
}

// Asked are recipients that are asked for their language.
var Asked = []func(context.Context) error{
	func(ctx context.Context) error {
		return mail.To(users.Right{Address: to}).Send(ctx, users.Greeting{})
	},
	func(ctx context.Context) error {
		return mail.To(&users.Addressed{Address: to}).Send(ctx, users.Greeting{})
	},
	func(ctx context.Context) error {
		// The framework asks the pointer of a value too.
		return mail.To(users.Addressed{Address: to}).Send(ctx, users.Greeting{})
	},
}

var shared mail.Mailer

// Held send in the language that is chosen away from the chain with To.
var Held = []func(context.Context) error{
	func(ctx context.Context) error {
		mailer := mail.Locale("es")

		return mailer.To(users.Picked{Address: to}).Send(ctx, users.Greeting{})
	},
	func(ctx context.Context) error {
		pending := mail.To(users.Picked{Address: to})
		pending = pending.Locale("es")

		return pending.Send(ctx, users.Greeting{})
	},
	func(ctx context.Context) error {
		return spanish(mail.To(users.Picked{Address: to})).Send(ctx, users.Greeting{})
	},
	func(ctx context.Context) error {
		shared = *mail.Locale("es")

		return shared.To(users.Picked{Address: to}).Send(ctx, users.Greeting{})
	},
	func(ctx context.Context) error {
		kept := struct{ mailer *mail.Mailer }{mail.Locale("es")}

		return kept.mailer.To(users.Picked{Address: to}).Send(ctx, users.Greeting{})
	},
	func(ctx context.Context) error {
		var own struct{ mail.Mailer }
		own.Mailer = *mail.Locale("es")

		return own.To(users.Picked{Address: to}).Send(ctx, users.Greeting{})
	},
}

func spanish(m *mail.Mailer) *mail.Mailer { return m.Locale("es") }

// Own are recipients whose method a package calls, or that have none, and ones that
// have a report already.
func Own(ctx context.Context, user mail.Recipient, listening users.Listening, others []mail.Recipient) {
	_ = mail.To(users.Own{}, users.Spoken{}, users.Quiet{}, Mine{}, user, listening).Send(ctx, users.Greeting{})
	_ = mail.To(others...).Send(ctx, users.Greeting{})
	_ = users.Called{}.PreferredLocale(ctx, 1)
	_ = mail.To(users.Called{}).Send(ctx, users.Greeting{})
	_ = mail.To(users.Contextual{}).Send(ctx, users.Greeting{})
}

// Chosen sends in a language that the chain chooses.
func Chosen(ctx context.Context, m *mail.Mailer, picked users.Picked, sought users.Sought, expressed users.Expressed) {
	_ = m.Locale("es").To(picked).Send(ctx, users.Greeting{})
	_ = (mail.To(sought)).Locale("es").Send(ctx, users.Greeting{})
	_ = (*mail.Mailer).To(m, expressed)
}

// Generic sends to a type that its caller chooses.
func Generic[T mail.Recipient](ctx context.Context, user T, several ...T) {
	_ = mail.To(user).Send(ctx, users.Greeting{})
	_ = mail.To(several[0]).Send(ctx, users.Greeting{})
}
