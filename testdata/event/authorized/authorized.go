// Package authorized gives applications the channels that package subscribed registers.
package authorized

import (
	"go.laravel.com"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/event/subscribed"
)

// Cases each authorize a channel.
var Cases = []subscribed.Case{
	{Subscribe: "private-orders.1", Options: func() laravel.Options { return laravel.Options{Routes: laravel.Routes{Channels: subscribed.Orders}} }}, // want `the callback of the channel orders\.\{id\} reads the parameter "order", which the pattern doesn't have, so it is always empty$`
	{Subscribe: "private-invoices.1", Options: func() laravel.Options {
		return laravel.Options{Routes: laravel.Routes{Channels: subscribed.Invoices}}
	}},
	{Subscribe: "private-stock.1", Options: stock, Callback: "inStock"},
}

func stock() laravel.Options { return laravel.Options{Routes: laravel.Routes{Channels: Stock}} }

// Stock registers a channel, and is given to an application here.
func Stock(channel *routing.Channels) {
	channel.PrivateRequest("stock.{item}", inStock)
}

func inStock(r *web.Request) (bool, error) {
	return r.PathValue("id") == "1", nil // want `the callback of the channel stock\.\{item\} reads the parameter "id", which the pattern doesn't have, so it is always empty$`
}

// Mounted gives Rooms the channels of a route with a tenant. So where an application is
// given it, too, there is no report.
func Mounted(route *routing.Router) laravel.Routes {
	channels := &routing.Channels{}
	subscribed.Rooms(channels)
	route.Post("/{tenant}/broadcasting/auth", channels.Authorize)

	return laravel.Routes{Channels: subscribed.Rooms}
}
