package subscribed

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// The oracle runs nothing of this file.

// Keyless isn't a model, so FromRoute panics before it reads a parameter.
type Keyless struct{ Name string }

type desk struct{}

func (desk) allow(r *web.Request) (bool, error) { return r.PathValue("id") == "1", nil }

// Allow may be the callback of another package, too.
func Allow(r *web.Request) (bool, error) { return r.PathValue("id") == "1", nil }

func called(r *web.Request) (bool, error) { return r.PathValue("id") == "1", nil }

func unregistered(r *web.Request) (bool, error) { return called(r) }

func of[T any](r *web.Request) (bool, error) { return found(model.FromRoute[T](r)) }

func generic[T any]() laravel.Routes {
	return laravel.Routes{Channels: func(channel *routing.Channels) {
		channel.PrivateRequest("orders.{id}", func(r *web.Request) (bool, error) { return found(model.FromRoute[T](r)) })
	}}
}

// A plan isn't given to an application.
type plan struct {
	Channels func(channel *routing.Channels)
}

var _ = plan{Channels: func(channel *routing.Channels) {
	channel.PrivateRequest("orders", func(r *web.Request) (bool, error) { return r.PathValue("id") == "1", nil })
}}

type key struct{ context.Context }

func (key) PathValue(string) string { return "1" }

func queried(r *web.Request) (*model.Builder[Order], *web.Request) { return model.Query[Order](), r }

func registered(app *laravel.Registrar) (*laravel.Registrar, func(channel *routing.Channels)) {
	return app, func(channel *routing.Channels) {
		channel.PrivateRequest("orders", func(r *web.Request) (bool, error) { return r.PathValue("id") == "1", nil })
	}
}

// Pack gives the method and its receiver by one call.
type Pack struct{}

// Register gives the application its channels.
func (Pack) Register(app *laravel.Registrar) error {
	(*laravel.Registrar).Channels(registered(app))

	return nil
}

// Unsure are options whose callbacks read a parameter that may be there, or in a way that
// isn't followed.
func Unsure(name, slug string, names []string, other *web.Request) []laravel.Routes {
	unread := func(channel *routing.Channels) {
		channel.PrivateRequest("orders.{order}", func(r *web.Request) (bool, error) { return r.PathValue("id") == "1", nil })
	}
	callback := func(r *web.Request) (bool, error) { return r.PathValue("id") == "1", nil }

	return []laravel.Routes{
		generic[Order](),
		{Channels: unread},
		{Channels: nil},
		{Health: "/up"},
		{Channels: func(*routing.Channels) {}},
		{Channels: func(channel *routing.Channels) {
			channel.PrivateRequest("a.{order}", callback)
			channel.PrivateRequest("b.{order}", desk{}.allow)
			channel.PrivateRequest("c.{order}", Allow)
			channel.PrivateRequest("d.{order}", called)
			channel.PrivateRequest("e.{id}", of[Order])
			channel.PrivateRequest(slug+".{order}", func(r *web.Request) (bool, error) { return r.PathValue("id") == "1", nil })
			(*routing.Channels).PrivateRequest(channel, "f.{order}", func(r *web.Request) (bool, error) { return r.PathValue("id") == "1", nil })
			channel.PrivateRequest("g", func(*web.Request) (bool, error) { return true, nil })
			channel.PrivateRequest("h", func(_ *web.Request) (bool, error) { return true, nil })
		}},
		{Channels: func(channel *routing.Channels) {
			channel.PrivateRequest("a", func(r *web.Request) (bool, error) { return r.PathValue(name) == "1", nil })
			channel.PrivateRequest("b", func(r *web.Request) (bool, error) { return other.PathValue("id") == "1" && r != nil, nil })
			channel.PrivateRequest("c", func(r *web.Request) (bool, error) { return found(model.FromRoute[Order](r, names...)) })
			channel.PrivateRequest("d", func(r *web.Request) (bool, error) { return found(model.FromRoute[Order](r, "id", "slug")) })
			channel.PrivateRequest("e", func(r *web.Request) (bool, error) { return found(model.FromRoute[Order](key{r})) })
			channel.PrivateRequest("f", func(r *web.Request) (bool, error) { return found(model.FromRoute[Keyless](r)) })
			channel.PrivateRequest("i", func(r *web.Request) (bool, error) {
				return found((*model.Builder[Order]).FromRoute(queried(r)))
			})
			channel.PrivateRequest("g", func(r *web.Request) (bool, error) {
				read := r.PathValue

				return read("id") == "1", nil
			})
			channel.PrivateRequest("h", func(r *web.Request) (bool, error) {
				r = other

				return r.PathValue("id") == "1", nil
			})
		}},
		{Channels: func(channel *routing.Channels) {
			channel = &routing.Channels{}
			channel.PrivateRequest("orders", func(r *web.Request) (bool, error) { return r.PathValue("id") == "1", nil })
		}},
		{Channels: func(channel *routing.Channels) {
			own := &routing.Channels{}
			own.PrivateRequest("orders", func(r *web.Request) (bool, error) { return r.PathValue("id") == "1", nil })
			channel.PrivateRequest("orders", unregistered)
		}},
		{Channels: Shared},
	}
}

// Shared registers channels of a route with a tenant, too.
func Shared(channel *routing.Channels) {
	channel.PrivateRequest("orders", func(r *web.Request) (bool, error) { return r.PathValue("tenant") == "7", nil })
}

// Mounted gives Shared the channels of such a route.
func Mounted(route *routing.Router) {
	channels := &routing.Channels{}
	Shared(channels)
	route.Post("/{tenant}/broadcasting/auth", channels.Authorize)
}
