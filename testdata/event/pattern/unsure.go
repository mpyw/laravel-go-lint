package pattern

import (
	"go.laravel.com/broadcast"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// The oracle runs nothing of this file.

// Rooms authorizes channels in a way of its own.
type Rooms struct{}

// Private isn't the framework's.
func (Rooms) Private(string, func(*web.Request) (bool, error)) {}

func all() (string, func(*web.Request) (bool, error)) { return "orders/{order}", allow }

// Unsure authorizes channels whose pattern isn't read. A name to broadcast on isn't a
// pattern.
func Unsure(channel *routing.Channels, slug string) {
	channel.PrivateRequest("orders/"+slug, allow)
	channel.PrivateRequest(all())
	register := channel.PrivateRequest
	register("orders/{order}", allow)
	Rooms{}.Private("orders/{order}", allow)
	_ = broadcast.Private("orders/{order}")
}
