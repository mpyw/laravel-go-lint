// Package tenanted serves channels behind a middleware that sets a parameter. It imports
// the package that does so only through another.
package tenanted

import (
	"go.laravel.com"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/event/stack"
	"example.com/app/event/subscribed"
)

// Applications have the parameter in each callback.
func Applications() []laravel.Options {
	return []laravel.Options{
		{Middleware: stack.Middleware, Routes: laravel.Routes{Channels: subscribed.Rooms}},
		{Middleware: stack.Middleware, Routes: laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.PrivateRequest("orders", func(r *web.Request) (bool, error) { return r.PathValue("tenant") == "7", nil })
		}}},
	}
}
