// Package aliasedchannels registers channels where their type has another name.
package aliasedchannels

import (
	"go.laravel.com"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Channels are the channels of an application.
type Channels = routing.Channels

func allow(*web.Request) (bool, error) { return true, nil }

func deny(*web.Request) (bool, error) { return false, nil }

// Routes has a channel that an earlier one takes the name of.
func Routes() laravel.Routes {
	return laravel.Routes{Channels: func(c *Channels) {
		c.PrivateRequest("orders.{order}", allow)
		c.PrivateRequest("orders.latest", deny) // want `^the callback of the private channel orders\.latest never decides who may join, since orders\.\{order\} comes first and matches it: register orders\.latest before orders\.\{order\}$`
	}}
}
