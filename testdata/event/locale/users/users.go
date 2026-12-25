// Package users holds recipients with a PreferredLocale method.
package users

import (
	"context"

	"go.laravel.com/mail"
)

// Locale is a language of the application.
type Locale string

// Address is where a user is sent email.
type Address string

// MailAddress is the address of a.
func (a Address) MailAddress() mail.Address { return mail.Address{Email: string(a)} }

// Contextual takes a context.
type Contextual struct{ Address }

// PreferredLocale is never called.
func (Contextual) PreferredLocale(context.Context) string { return "es" }

// Pointed gives a pointer.
type Pointed struct{ Address }

// PreferredLocale is never called.
func (p *Pointed) PreferredLocale() *string {
	es := "es"

	return &es
}

// Named gives a type of its own.
type Named struct{ Address }

// PreferredLocale is never called.
func (Named) PreferredLocale() Locale { return "es" }

// Failing may fail.
type Failing struct{ Address }

// PreferredLocale is never called.
func (Failing) PreferredLocale() (string, error) { return "es", nil }

// Embedded has its method from the type it embeds.
type Embedded struct{ Contextual }

// Right is called.
type Right struct{ Address }

// PreferredLocale is called.
func (Right) PreferredLocale() string { return "es" }

// Addressed is called, through its pointer.
type Addressed struct{ Address }

// PreferredLocale is called.
func (*Addressed) PreferredLocale() string { return "es" }

// Own is a type whose method the package calls itself.
type Own struct{ Address }

// PreferredLocale is one that the package calls.
func (Own) PreferredLocale(context.Context) string { return "es" }

// Greet calls the method of Own.
func Greet(ctx context.Context, o Own) string { return o.PreferredLocale(ctx) }

// Spoken is a method that the package calls through an interface.
type Spoken struct{ Address }

// PreferredLocale is one that the package calls through an interface.
func (Spoken) PreferredLocale(context.Context, string) string { return "es" }

type speaker interface {
	PreferredLocale(context.Context, string) string
}

// Speak calls the method of a speaker.
func Speak(ctx context.Context, s speaker) string { return s.PreferredLocale(ctx, "US") }

// Quiet has no method.
type Quiet struct{ Address }

// Picked is a recipient of a chain that chooses its language.
type Picked struct{ Address }

// PreferredLocale is never called.
func (Picked) PreferredLocale(context.Context, int) string { return "es" }

// Sought is one of a chain that chooses its language after To.
type Sought struct{ Address }

// PreferredLocale is never called.
func (Sought) PreferredLocale(context.Context, int) string { return "es" }

// Expressed is a recipient of a method expression.
type Expressed struct{ Address }

// PreferredLocale is never called.
func (Expressed) PreferredLocale(context.Context, int) string { return "es" }

// Called is one whose method the package that sends calls.
type Called struct{ Address }

// PreferredLocale is one that another package calls.
func (Called) PreferredLocale(context.Context, int) string { return "es" }

// Listening is a recipient that is an interface.
type Listening interface {
	mail.Recipient
	PreferredLocale(context.Context, int) string
}

// Noted is a recipient whose notification calls its method.
type Noted struct{ Address }

// PreferredLocale is one that package noted calls.
func (Noted) PreferredLocale() Locale { return "es" }

// Welcomed is a recipient whose email calls its method.
type Welcomed struct{ Address }

// PreferredLocale is one that package noted calls.
func (Welcomed) PreferredLocale() Locale { return "es" }

// Heard is a recipient whose method is called through an interface.
type Heard struct{ Address }

// PreferredLocale is one that package noted calls through an interface.
func (Heard) PreferredLocale(region string) Locale { return Locale("es" + region) }

// Valued is a recipient whose method is called as a value.
type Valued struct{ Address }

// PreferredLocale is one that package noted calls as a value.
func (Valued) PreferredLocale() Locale { return "es" }

// Deep is a recipient whose method a package below package noted calls.
type Deep struct{ Address }

// PreferredLocale is one that package noted/deep calls.
func (Deep) PreferredLocale() Locale { return "es" }

// Unheard is a recipient whose method no package calls.
type Unheard struct{ Address }

// PreferredLocale is never called.
func (Unheard) PreferredLocale() Locale { return "es" }
