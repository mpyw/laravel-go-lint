package shadowed

import (
	"go.laravel.com"
	"go.laravel.com/routing"

	"example.com/app/event/billing"
)

// The oracle runs nothing of this file.

var packages = []laravel.Package{billing.Billing{}}

// Unsure are channels of which the first may not be there, or aren't followed.
func Unsure(table string, again bool, other *routing.Channels) []func(*routing.Channels) {
	ask := billing.Asks("")

	return []func(*routing.Channels){
		func(channel *routing.Channels) {
			if again {
				channel.PrivateRequest("orders.{order}", ask)
			}
			channel.PrivateRequest("orders.latest", billing.Asks(""))
		},
		func(channel *routing.Channels) {
			if again {
				goto latest
			}
			channel.PrivateRequest("orders.{order}", billing.Asks(""))
		latest:
			channel.PrivateRequest("orders.latest", billing.Asks(""))
		},
		func(channel *routing.Channels) {
			channel.PrivateRequest("orders.{order}", billing.Asks(""))
			channel = other
			channel.PrivateRequest("orders.latest", billing.Asks(""))
		},
		func(channel *routing.Channels) {
			other.PrivateRequest("orders.{order}", billing.Asks(""))
			channel.PrivateRequest("orders.latest", billing.Asks(""))
		},
		func(channel *routing.Channels) {
			channel.PrivateRequest(table+".{order}", billing.Asks(""))
			channel.PrivateRequest("orders.latest", billing.Asks(""))
			channel.PrivateRequest(table+".latest", billing.Asks(""))
		},
		func(channel *routing.Channels) {
			channel.PrivateRequest("orders.{order}", billing.Asks(""))
			channel.PresenceRequest("orders.latest", billing.Joins(""))
			channel.PrivateRequest("orders.latest.lines", billing.Asks(""))
			channel.PrivateRequest("teams.latest", billing.Asks(""))
		},
		func(channel *routing.Channels) {
			register := func() { channel.PrivateRequest("orders.{order}", billing.Asks("")) }
			channel.PrivateRequest("orders.latest", billing.Asks(""))
			register()
		},
		// The helper may return before it registers the first one.
		func(channel *routing.Channels) {
			billing.Some(channel)
			channel.PrivateRequest("invoices.latest", billing.Asks(""))
		},
		func(channel *routing.Channels) {
			billing.Invoices(other)
			again := func(*routing.Channels) {}
			again(channel)
			channel.PrivateRequest("invoices.latest", billing.Asks(""))
		},
		recursive,
	}
}

// recursive calls itself for the lines of an order.
func recursive(channel *routing.Channels) {
	channel.PrivateRequest("orders.latest", billing.Asks(""))
	recursive(channel)
	channel.PrivateRequest("orders.{order}", billing.Asks(""))
}

// Chosen are options whose packages or channels aren't known.
func Chosen(chosen laravel.Package, channels func(*routing.Channels), routes laravel.Routes) []laravel.Options {
	return []laravel.Options{
		{Packages: packages, Routes: laravel.Routes{Channels: billing.Latest}},
		{Packages: []laravel.Package{chosen}, Routes: laravel.Routes{Channels: billing.Latest}},
		{Packages: []laravel.Package{0: billing.Billing{}}, Routes: laravel.Routes{Channels: billing.Latest}},
		{Packages: []laravel.Package{billing.Billing{}}, Routes: laravel.Routes{Channels: channels}},
		{Packages: []laravel.Package{billing.Billing{}}, Routes: laravel.Routes{Channels: chooser()}},
		{Packages: []laravel.Package{billing.Billing{}}, Routes: laravel.Routes{Health: "/up"}},
		{Packages: []laravel.Package{billing.Billing{}}, Routes: routes},
		{Packages: []laravel.Package{Outer{}}, Routes: laravel.Routes{Channels: billing.Latest}},
	}
}

func chooser() func(*routing.Channels) { return billing.Latest }

// Outer gives a registrar that isn't its own the channels.
type Outer struct{ app *laravel.Registrar }

// Register gives another registrar the channels of invoices.
func (o Outer) Register(app *laravel.Registrar) error {
	o.app.Channels(billing.Invoices)

	return nil
}
