// Package shadowed holds the cases of the broadcast channels that an earlier one takes the
// names of. The oracle subscribes to a channel of each, and notes whose callback decides.
package shadowed

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/event/billing"
	"example.com/app/event/subscribed"
)

func serve(channels func(*routing.Channels)) laravel.Options {
	return laravel.Options{Routes: laravel.Routes{Channels: channels}}
}

// A Case is an application, and a channel that a user subscribes to.
type Case struct {
	Subscribe string
	// Meant is the pattern whose callback should decide. In a case with a want, another
	// one does.
	Meant   string
	Options func() laravel.Options
	// Callback names the function of the file that has the want, when that isn't Options.
	Callback string
	// Path is where the channels are authorized, when that isn't /broadcasting/auth.
	Path string
}

// Cases each have a channel for the name.
var Cases = []Case{
	{Subscribe: "private-orders.latest", Meant: "orders.latest", Options: func() laravel.Options {
		return serve(func(channel *routing.Channels) {
			channel.PrivateRequest("orders.{order}", billing.Asks("orders.{order}"))
			channel.PrivateRequest("orders.latest", billing.Asks("orders.latest")) // want `^the callback of the private channel orders\.latest is never asked who may join, since orders\.\{order\} is registered before it and matches each of its names, so the callback of orders\.\{order\} decides: register orders\.latest before orders\.\{order\}$`
		})
	}},
	{Subscribe: "private-orders.latest", Meant: "orders.latest", Options: func() laravel.Options {
		return serve(func(channel *routing.Channels) {
			channel.PrivateRequest("orders.latest", billing.Asks("orders.latest"))
			channel.PrivateRequest("orders.{order}", billing.Asks("orders.{order}"))
		})
	}},
	{Subscribe: "private-orders.1", Meant: "orders.{id}", Options: func() laravel.Options {
		return serve(func(channel *routing.Channels) {
			channel.PrivateRequest("orders.{order}", billing.Asks("orders.{order}"))
			channel.PrivateRequest("orders.{id}", billing.Asks("orders.{id}")) // want `^the callback of the private channel orders\.\{id\} is never asked who may join, since orders\.\{order\} is registered before it and matches each of its names, so the callback of orders\.\{order\} decides$`
		})
	}},
	{Subscribe: "presence-teams.7.staff", Meant: "teams.{team}.staff", Options: func() laravel.Options {
		return serve(func(channel *routing.Channels) {
			channel.PrivateRequest("teams.{team}.{room}", billing.Asks("private teams.{team}.{room}"))
			channel.PresenceRequest("teams.{team}", billing.Joins("teams.{team}"))
			channel.PresenceRequest("teams.{team}.{room}", billing.Joins("teams.{team}.{room}"))
			channel.PresenceRequest("teams.{team}.staff", billing.Joins("teams.{team}.staff")) // want `^the callback of the presence channel teams\.\{team\}\.staff is never asked who may join, since teams\.\{team\}\.\{room\} is registered before it and matches each of its names, so the callback of teams\.\{team\}\.\{room\} decides: register teams\.\{team\}\.staff before teams\.\{team\}\.\{room\}$`
		})
	}},
	{Subscribe: "private-orders.latest", Meant: "orders.latest", Options: func() laravel.Options {
		return serve(func(channel *routing.Channels) {
			channel.Private("orders.{order}", func(*web.Request, *subscribed.User) (bool, error) { return billing.Asks("orders.{order}")(nil) })
			channel.Private[subscribed.User]("orders.latest", func(*web.Request, *subscribed.User) (bool, error) { return billing.Asks("orders.latest")(nil) }) // want `^the callback of the private channel orders\.latest is never asked who may join, since orders\.\{order\} is registered before it and matches each of its names, so the callback of orders\.\{order\} decides: register orders\.latest before orders\.\{order\}$`
		})
	}},
	// The second channel has names of its own too.
	{Subscribe: "private-orders.1", Meant: "orders.{order}", Options: func() laravel.Options {
		return serve(func(channel *routing.Channels) {
			channel.PrivateRequest("{table}.latest", billing.Asks("{table}.latest"))
			channel.PrivateRequest("orders.{order}", billing.Asks("orders.{order}"))
		})
	}},
	{Subscribe: "private-orders.latest", Meant: "orders.latest", Options: func() laravel.Options {
		return serve(func(channel *routing.Channels) {
			{
				channel.PrivateRequest("{table}.{row}", billing.Asks("{table}.{row}"))
			}
			if channel != nil {
				channel.PrivateRequest("orders.latest", billing.Asks("orders.latest")) // want `^the callback of the private channel orders\.latest is never asked who may join, since \{table\}\.\{row\} is registered before it and matches each of its names, so the callback of \{table\}\.\{row\} decides: register orders\.latest before \{table\}\.\{row\}$`
			}
		})
	}},
	{Subscribe: "private-orders.latest", Meant: "orders.latest", Options: func() laravel.Options {
		return serve(func(channel *routing.Channels) {
			channel.PrivateRequest("orders.{order}", billing.Asks("orders.{order}"))
			func() {
				channel.PrivateRequest("orders.latest", billing.Asks("orders.latest")) // want `^the callback of the private channel orders\.latest is never asked who may join, since orders\.\{order\} is registered before it and matches each of its names, so the callback of orders\.\{order\} decides: register orders\.latest before orders\.\{order\}$`
			}()
		})
	}},
	// Another application may not have the first channel.
	{Subscribe: "private-orders.latest", Meant: "orders.latest", Options: func() laravel.Options {
		return serve(func(channel *routing.Channels) {
			if channel != nil {
				channel.PrivateRequest("{table}.{row}", billing.Asks("{table}.{row}"))
			}
			channel.PrivateRequest("orders.{order}", billing.Asks("orders.{order}"))
			channel.PrivateRequest("orders.latest", billing.Asks("orders.latest")) // want `^the callback of the private channel orders\.latest is never asked who may join, since orders\.\{order\} is registered before it and matches each of its names$`
		})
	}},
	{Subscribe: "private-orders.latest", Meant: "orders.latest", Options: func() laravel.Options {
		return serve(func(channel *routing.Channels) {
			channel.PrivateRequest("orders.{order}", billing.Asks("orders.{order}"))
			if channel != nil {
				channel.PrivateRequest("{table}.{row}", billing.Asks("{table}.{row}"))
			}
			channel.PrivateRequest("orders.latest", billing.Asks("orders.latest")) // want `^the callback of the private channel orders\.latest is never asked who may join, since orders\.\{order\} is registered before it and matches each of its names, so the callback of orders\.\{order\} decides: register orders\.latest before orders\.\{order\}$`
		})
	}},
	// The one callback decides for both.
	{Subscribe: "private-orders.latest", Meant: "either", Options: func() laravel.Options {
		return serve(func(channel *routing.Channels) {
			channel.PrivateRequest("orders.{order}", either)
			channel.PrivateRequest("orders.latest", either)
		})
	}},
	{Subscribe: "private-invoices.latest", Meant: "invoices.latest", Options: func() laravel.Options {
		return serve(func(channel *routing.Channels) {
			billing.Invoices(channel)
			channel.PrivateRequest("invoices.latest", billing.Asks("invoices.latest")) // want `^the callback of the private channel invoices\.latest is never asked who may join, since invoices\.\{invoice\} at example\.com/app/event/billing/billing\.go:45 is registered before it and matches each of its names, so the callback of invoices\.\{invoice\} decides: register invoices\.latest before invoices\.\{invoice\}$`
		})
	}},
	{Subscribe: "private-invoices.latest", Meant: "invoices.latest", Options: func() laravel.Options {
		return serve(func(channel *routing.Channels) {
			channel.PrivateRequest("invoices.{invoice}", billing.Asks("invoices.{invoice}"))
			billing.Latest(channel) // want `^the callback of the private channel invoices\.latest at example\.com/app/event/billing/billing\.go:50 is never asked who may join, since invoices\.\{invoice\} is registered before it and matches each of its names, so the callback of invoices\.\{invoice\} decides: register invoices\.latest before invoices\.\{invoice\}$`
		})
	}},
	{Subscribe: "private-orders.latest", Meant: "orders.latest", Callback: "generic", Options: func() laravel.Options { return serve(generic[subscribed.User]) }},
	// The channel of orders.latest has a report where generic registers it.
	{Subscribe: "private-orders.1", Meant: "orders.{order}", Options: func() laravel.Options {
		return serve(func(channel *routing.Channels) {
			channel.PrivateRequest("{table}.{row}", billing.Asks("{table}.{row}"))
			generic[subscribed.User](channel) // want `^the callback of the private channel orders\.\{order\} at example\.com/app/event/shadowed/shadowed\.go:208 is never asked who may join, since \{table\}\.\{row\} is registered before it and matches each of its names, so the callback of \{table\}\.\{row\} decides: register orders\.\{order\} before \{table\}\.\{row\}$`
		})
	}},
	{Subscribe: "private-orders.latest", Meant: "orders.latest", Callback: "own", Path: "/own/broadcasting/auth", Options: func() laravel.Options {
		return laravel.Options{Routes: laravel.Routes{Web: own}}
	}},
	{Subscribe: "private-reports.latest", Meant: "reports.latest", Callback: "Register", Options: func() laravel.Options {
		return laravel.Options{Packages: []laravel.Package{Reports{}}}
	}},
	{Subscribe: "private-invoices.latest", Meant: "invoices.latest", Options: func() laravel.Options {
		return laravel.Options{
			Packages: []laravel.Package{billing.Billing{}},
			Routes:   laravel.Routes{Health: "/up", Channels: billing.Latest}, // want `^the callback of the private channel invoices\.latest at example\.com/app/event/billing/billing\.go:50 is never asked who may join, since invoices\.\{invoice\} at example\.com/app/event/billing/billing\.go:45 is registered before it and matches each of its names, so the callback of invoices\.\{invoice\} decides$`
		}
	}},
	{Subscribe: "private-invoices.latest", Meant: "invoices.latest", Options: func() laravel.Options {
		return laravel.Options{
			Routes: laravel.Routes{Channels: func(channel *routing.Channels) { // want `^the callback of the private channel invoices\.latest at example\.com/app/event/shadowed/shadowed\.go:152 is never asked who may join, since invoices\.\{invoice\} at example\.com/app/event/billing/billing\.go:45 is registered before it and matches each of its names, so the callback of invoices\.\{invoice\} decides$`
				channel.PrivateRequest("invoices.latest", billing.Asks("invoices.latest"))
			}},
			Packages: []laravel.Package{&billing.Billing{}},
		}
	}},
	{Subscribe: "private-invoices.latest", Meant: "invoices.latest", Options: func() laravel.Options {
		return laravel.Options{Packages: []laravel.Package{
			billing.Billing{},
			Late{}, // want `^the callback of the private channel invoices\.latest at example\.com/app/event/billing/billing\.go:50 is never asked who may join, since invoices\.\{invoice\} at example\.com/app/event/billing/billing\.go:45 is registered before it and matches each of its names, so the callback of invoices\.\{invoice\} decides$`
		}}
	}},
	{Subscribe: "private-invoices.latest", Meant: "invoices.latest", Options: func() laravel.Options {
		return laravel.Options{
			Packages: []laravel.Package{Panel[subscribed.User]{}},
			Routes:   laravel.Routes{Channels: billing.Latest}, // want `^the callback of the private channel invoices\.latest at example\.com/app/event/billing/billing\.go:50 is never asked who may join, since invoices\.\{invoice\} at example\.com/app/event/billing/billing\.go:45 is registered before it and matches each of its names, so the callback of invoices\.\{invoice\} decides$`
		}
	}},
	{Subscribe: "private-invoices.latest", Meant: "invoices.latest", Options: func() laravel.Options {
		return laravel.Options{
			Packages: []laravel.Package{&billing.Optional{}},
			Routes:   laravel.Routes{Channels: billing.Latest},
		}
	}},
}

// Twice are applications that don't boot.
var Twice = []func() laravel.Options{
	func() laravel.Options {
		return serve(func(channel *routing.Channels) {
			three(channel)
			three(channel) // want `the broadcast channel a is registered twice$`
		})
	},
	func() laravel.Options {
		return serve(func(channel *routing.Channels) {
			billing.Invoices(channel)
			billing.Invoices(channel) // want `the broadcast channel invoices\.\{invoice\} is registered twice$`
		})
	},
	func() laravel.Options {
		return laravel.Options{
			Packages: []laravel.Package{billing.Billing{}},
			Routes:   laravel.Routes{Channels: billing.Invoices}, // want `the broadcast channel invoices\.\{invoice\} is registered twice$`
		}
	},
}

func three(channel *routing.Channels) {
	channel.PrivateRequest("a", either)
	channel.PrivateRequest("b", either)
	channel.PrivateRequest("c", either)
}

func either(*web.Request) (bool, error) { return billing.Asks("either")(nil) }

func generic[U any](channel *routing.Channels) {
	channel.PrivateRequest("orders.{order}", billing.Asks("orders.{order}"))
	channel.PrivateRequest("orders.latest", billing.Asks("orders.latest")) // want `^the callback of the private channel orders\.latest is never asked who may join, since orders\.\{order\} is registered before it and matches each of its names, so the callback of orders\.\{order\} decides: register orders\.latest before orders\.\{order\}$`
	channel.Private("users.{user}.posts", func(*web.Request, *U) (bool, error) { return true, nil })
}

func own(route *routing.Router, _ *config.Config) {
	channels := &routing.Channels{}
	channels.PrivateRequest("orders.{order}", billing.Asks("orders.{order}"))
	channels.PrivateRequest("orders.latest", billing.Asks("orders.latest")) // want `^the callback of the private channel orders\.latest is never asked who may join, since orders\.\{order\} is registered before it and matches each of its names, so the callback of orders\.\{order\} decides: register orders\.latest before orders\.\{order\}$`
	route.Post("/own/broadcasting/auth", channels.Authorize)
}

// Reports is a package that gives the application its channels in two parts.
type Reports struct{}

// Register gives the application the channels of reports.
func (Reports) Register(app *laravel.Registrar) error {
	app.Channels(func(channel *routing.Channels) {
		channel.PrivateRequest("reports.{report}", billing.Asks("reports.{report}"))
	})
	app.Channels(func(channel *routing.Channels) { // want `^the callback of the private channel reports\.latest at example\.com/app/event/shadowed/shadowed\.go:229 is never asked who may join, since reports\.\{report\} at example\.com/app/event/shadowed/shadowed\.go:226 is registered before it and matches each of its names, so the callback of reports\.\{report\} decides: register reports\.latest before reports\.\{report\}$`
		channel.PrivateRequest("reports.latest", billing.Asks("reports.latest"))
	})

	return nil
}

// Late is a package that registers a channel of another one.
type Late struct{}

// Register gives the application the channel.
func (Late) Register(app *laravel.Registrar) error {
	app.Channels(billing.Latest)

	return nil
}

// Panel is a package for any type of user.
type Panel[U any] struct{ User U }

// Register gives the application the channels of invoices.
func (Panel[U]) Register(app *laravel.Registrar) error {
	app.Channels(billing.Invoices)

	return nil
}
