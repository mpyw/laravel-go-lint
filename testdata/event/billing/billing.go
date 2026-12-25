// Package billing is a package that registers channels, for the cases of package shadowed.
package billing

import (
	"go.laravel.com"
	"go.laravel.com/broadcast"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Asked is the pattern whose callback decided last.
var Asked string

// Asks returns a callback of a private channel, which notes the pattern and lets the user
// join.
func Asks(pattern string) func(*web.Request) (bool, error) {
	return func(*web.Request) (bool, error) {
		Asked = pattern

		return true, nil
	}
}

// Joins is the same for a presence channel.
func Joins(pattern string) func(*web.Request) (*broadcast.Member, error) {
	return func(*web.Request) (*broadcast.Member, error) {
		Asked = pattern

		return &broadcast.Member{ID: "1"}, nil
	}
}

// Billing registers its channels.
type Billing struct{}

// Register gives the application the channels of invoices.
func (Billing) Register(app *laravel.Registrar) error {
	app.Channels(Invoices)

	return nil
}

// Invoices registers the channel of each invoice.
func Invoices(channel *routing.Channels) {
	channel.PrivateRequest("invoices.{invoice}", Asks("invoices.{invoice}"))
}

// Latest registers a channel that comes too late after Invoices.
func Latest(channel *routing.Channels) {
	channel.PrivateRequest("invoices.latest", Asks("invoices.latest"))
}

// Some registers a channel in some applications only.
func Some(channel *routing.Channels) {
	if Asked == "none" {
		return
	}
	channel.PrivateRequest("invoices.{some}", Asks("invoices.{some}"))
}

// Optional is a package that may register no channel.
type Optional struct{ Channels bool }

// Register gives the application its channels when it has any.
func (p *Optional) Register(app *laravel.Registrar) error {
	if p.Channels {
		app.Channels(Invoices)
	}

	return nil
}
