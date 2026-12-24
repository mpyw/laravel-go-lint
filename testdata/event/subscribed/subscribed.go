// Package subscribed holds the cases of the broadcast channels that no one can
// subscribe to. The oracle subscribes to the channel of each. One with a want must be
// refused, and one without must be granted.
package subscribed

import (
	"go.laravel.com"
	"go.laravel.com/broadcast"
	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// A User is who subscribes.
type User struct{ ID int64 }

// AuthIdentifier identifies the user.
func (User) AuthIdentifier() string { return "1" }

// AuthPassword isn't read.
func (User) AuthPassword() string { return "" }

// AuthRememberToken isn't read.
func (User) AuthRememberToken() string { return "" }

// An Order has the ID 1 and the slug first.
type Order struct {
	ID   int64
	Slug string
}

// An Article has the same, and is found by its slug.
type Article struct {
	ID   int64
	Slug string
}

// RouteKeyName names the column that FromRoute looks in, and not the parameter.
func (Article) RouteKeyName() string { return slug }

const slug = "slug"

func found[T any](_ T, err error) (bool, error) { return err == nil, err }

func member(id string) *broadcast.Member {
	if id == "" {
		return nil
	}

	return &broadcast.Member{ID: id}
}

func serve(routes laravel.Routes) laravel.Options { return laravel.Options{Routes: routes} }

// A Case is an application, and a channel that a signed-in user subscribes to.
type Case struct {
	Subscribe string
	Options   func() laravel.Options
	// Callback names the function of the file that has the want, when that isn't Options.
	Callback string
	// Path is where the channels are authorized, when that isn't /broadcasting/auth.
	Path string
}

// Cases each authorize a channel.
var Cases = []Case{
	{Subscribe: "private-orders.1", Options: func() laravel.Options {
		return serve(laravel.Routes{Health: "/up", Channels: func(channel *routing.Channels) {
			channel.PrivateRequest("orders.{id}", func(r *web.Request) (bool, error) { return found(model.FromRoute[Order](r)) }) // want `the callback of the channel orders\.\{id\} always gets an empty "order", since the pattern has only \{id\}: pass "id" to FromRoute, or name the parameter \{order\} in the pattern$`
		}})
	}},
	{Subscribe: "private-orders.1", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.PrivateRequest("orders.{order}", func(r *web.Request) (bool, error) { return found(model.FromRoute[Order](r, "id")) }) // want `the callback of the channel orders\.\{order\} always gets an empty "id", since the pattern has only \{order\}: read "order", or name the parameter \{id\} in the pattern$`
		}})
	}},
	{Subscribe: "private-orders.first", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.PrivateRequest("orders.{order}", func(r *web.Request) (bool, error) { return found(model.FromRouteBy[Order](r, "slug", "slug")) }) // want `the callback of the channel orders\.\{order\} always gets an empty "slug", since the pattern has only \{order\}: read "order", or name the parameter \{slug\} in the pattern$`
		}})
	}},
	{Subscribe: "private-orders.1", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.PrivateRequest("orders.{id}", func(r *web.Request) (bool, error) { return found(model.Query[Order]().FromRoute(r)) }) // want `the callback of the channel orders\.\{id\} always gets an empty "order", since the pattern has only \{id\}: pass "id" to FromRoute, or name the parameter \{order\} in the pattern$`
		}})
	}},
	{Subscribe: "private-orders.first", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.PrivateRequest("orders.{order}", func(r *web.Request) (bool, error) { return found(model.Query[Order]().FromRouteBy(r, slug, "slug")) }) // want `the callback of the channel orders\.\{order\} always gets an empty "slug", since the pattern has only \{order\}: read "order", or name the parameter \{slug\} in the pattern$`
		}})
	}},
	{Subscribe: "private-articles.first", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.PrivateRequest("articles.{slug}", func(r *web.Request) (bool, error) { return found(model.FromRoute[Article](r)) }) // want `the callback of the channel articles\.\{slug\} always gets an empty "article", since the pattern has only \{slug\}: pass "slug" to FromRoute, or name the parameter \{article\} in the pattern$`
		}})
	}},
	{Subscribe: "private-orders.1", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.PrivateRequest("orders.{order}", func(r *web.Request) (bool, error) { return found(r.PathInt("id")) }) // want `the callback of the channel orders\.\{order\} always gets an empty "id", since the pattern has only \{order\}: read "order", or name the parameter \{id\} in the pattern$`
		}})
	}},
	{Subscribe: "private-orders.1", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.Private("orders.{order}", func(r *web.Request, _ *User) (bool, error) { return r.PathValue("id") == "1", nil }) // want `the callback of the channel orders\.\{order\} always gets an empty "id", since the pattern has only \{order\}: read "order", or name the parameter \{id\} in the pattern$`
		}})
	}},
	{Subscribe: "private-orders.1", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.Private[User]("orders.{order}", func(r *web.Request, _ *User) (bool, error) { return r.PathValue("id") == "1", nil }) // want `the callback of the channel orders\.\{order\} always gets an empty "id", since the pattern has only \{order\}: read "order", or name the parameter \{id\} in the pattern$`
		}})
	}},
	{Subscribe: "presence-teams.7", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.Presence("teams.{team}", func(r *web.Request, _ *User) (*broadcast.Member, error) { return member(r.PathValue("id")), nil }) // want `the callback of the channel teams\.\{team\} always gets an empty "id", since the pattern has only \{team\}: read "team", or name the parameter \{id\} in the pattern$`
		}})
	}},
	{Subscribe: "presence-teams.7", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.PresenceRequest("teams.{team}", func(r *web.Request) (*broadcast.Member, error) { return member(r.PathValue("id")), nil }) // want `the callback of the channel teams\.\{team\} always gets an empty "id", since the pattern has only \{team\}: read "team", or name the parameter \{id\} in the pattern$`
		}})
	}},
	{Subscribe: "private-orders", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.PrivateRequest("orders", func(r *web.Request) (bool, error) { return func() bool { return r.PathValue("order") != "" }(), nil }) // want `the callback of the channel orders always gets an empty "order", since the pattern has no parameters: add \{order\} to the pattern$`
		}})
	}},
	{Subscribe: "private-orders.1", Callback: "order", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) { channel.PrivateRequest("orders.{id}", order) }})
	}},
	{Subscribe: "private-old.orders.1", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.PrivateRequest("orders.{order}", either)
			channel.PrivateRequest("old.orders.{id}", either)
		}})
	}},
	{Subscribe: "private-encrypted-orders.1", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.PrivateRequest("encrypted-orders.{order}", func(r *web.Request) (bool, error) { return true, nil }) // want `no one can subscribe to the private channel encrypted-orders\.\{order\}, since the framework refuses each name that starts with private-encrypted-: name it orders\.\{order\} here, in the event, and in the browser$`
		}})
	}},
	{Subscribe: "private-encrypted-orders.1", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.Private("encrypted-orders.{order}", func(r *web.Request, _ *User) (bool, error) { return r.PathValue("id") == "", nil }) // want `no one can subscribe to the private channel encrypted-orders\.\{order\}, since the framework refuses each name that starts with private-encrypted-: name it orders\.\{order\} here, in the event, and in the browser$`
		}})
	}},
	{Subscribe: "private-teams.7.rooms.1", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.PrivateRequest("teams.{team}.rooms.{room}", func(r *web.Request) (bool, error) { return r.PathValue("id") == "1", nil }) // want `the callback of the channel teams\.\{team\}\.rooms\.\{room\} always gets an empty "id", since the pattern has only \{team\} and \{room\}: read "team" or "room", or add \{id\} to the pattern$`
		}})
	}},
	{Subscribe: "private-orders.1", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.PrivateRequest("orders.{id}", func(r *web.Request) (bool, error) { return r.PathValue("order-id") == "1", nil }) // want `the callback of the channel orders\.\{id\} always gets an empty "order-id", since the pattern has only \{id\}: read "id"$`
		}})
	}},
	{Subscribe: "private-orders", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.PrivateRequest("orders", func(r *web.Request) (bool, error) { return r.PathValue("order-id") == "1", nil }) // want `the callback of the channel orders always gets an empty "order-id", since the pattern has no parameters$`
		}})
	}},
	{Subscribe: "private-orders.1", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.PrivateRequest("orders.{order}", func(r *web.Request) (bool, error) {
				return r.PathValue("order") == "1" && r.PathValue("team") == "7", nil // want `the callback of the channel orders\.\{order\} always gets an empty "team", since the pattern has only \{order\}: add \{team\} to the pattern$`
			})
		}})
	}},
	{Subscribe: "private-encrypted-encrypted-orders", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.PrivateRequest("encrypted-encrypted-orders", func(r *web.Request) (bool, error) { return true, nil }) // want `no one can subscribe to the private channel encrypted-encrypted-orders, since the framework refuses each name that starts with private-encrypted-: name it orders here, in the event, and in the browser$`
		}})
	}},
	{Subscribe: "private-encrypted-.1", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.PrivateRequest("encrypted-.{order}", func(r *web.Request) (bool, error) { return true, nil }) // want `no one can subscribe to the private channel encrypted-\.\{order\}, since the framework refuses each name that starts with private-encrypted-: name it otherwise here, in the event, and in the browser$`
		}})
	}},
	{Subscribe: "private-billing.1", Options: func() laravel.Options { return laravel.Options{Packages: []laravel.Package{Billing{}}} }, Callback: "billed"},
	{Subscribe: "private-orders.1", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.PrivateRequest("orders.{order}", func(r *web.Request) (bool, error) { return found(model.FromRoute[Order](r)) })
		}})
	}},
	{Subscribe: "private-orders.first", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.PrivateRequest("orders.{slug}", func(r *web.Request) (bool, error) { return found(model.FromRouteBy[Order](r, "slug", "slug")) })
		}})
	}},
	{Subscribe: "private-teams.7.orders.1", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.PrivateRequest("teams.{team}.orders.{order}", func(r *web.Request) (bool, error) {
				return r.PathValue("team") == "7" && r.PathValue("order") == "1", nil
			})
		}})
	}},
	{Subscribe: "presence-encrypted-teams.7", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.PresenceRequest("encrypted-teams.{team}", func(r *web.Request) (*broadcast.Member, error) { return member(r.PathValue("team")), nil })
		}})
	}},
	// Both sides may repeat the prefix. Then the subscription works.
	{Subscribe: "private-private-orders.1", Options: func() laravel.Options {
		return serve(laravel.Routes{Channels: func(channel *routing.Channels) {
			channel.PrivateRequest("private-orders.{order}", func(r *web.Request) (bool, error) { return found(model.FromRoute[Order](r)) })
		}})
	}},
	// This route has the parameter that the pattern doesn't have.
	{Subscribe: "private-orders", Path: "/teams/7/broadcasting/auth", Options: func() laravel.Options { return serve(laravel.Routes{Web: teams}) }},
	{Subscribe: "private-orders", Path: "/tenants/7/broadcasting/auth", Options: func() laravel.Options { return serve(laravel.Routes{Web: tenants}) }},
}

func order(r *web.Request) (bool, error) {
	return found(model.FromRoute[Order](r)) // want `the callback of the channel orders\.\{id\} always gets an empty "order", since the pattern has only \{id\}: pass "id" to FromRoute, or name the parameter \{order\} in the pattern$`
}

// either serves two patterns, and handles the parameter that one lacks.
func either(r *web.Request) (bool, error) {
	if id := r.PathValue("id"); id != "" {
		return id == "1", nil
	}

	return found(model.FromRoute[Order](r))
}

// Billing is a package that registers a channel.
type Billing struct{}

// Register gives the application its channels.
func (Billing) Register(app *laravel.Registrar) error {
	app.Channels(func(channel *routing.Channels) { channel.PrivateRequest("billing.{invoice}", billed) })

	return nil
}

func billed(r *web.Request) (bool, error) {
	return r.PathValue("id") == "1", nil // want `the callback of the channel billing\.\{invoice\} always gets an empty "id", since the pattern has only \{invoice\}: read "invoice", or name the parameter \{id\} in the pattern$`
}

func teams(route *routing.Router, _ *config.Config) {
	channels := &routing.Channels{}
	channels.PrivateRequest("orders", ofTeam)
	route.Post("/teams/{team}/broadcasting/auth", channels.Authorize)
}

func ofTeam(r *web.Request) (bool, error) { return r.PathValue("team") == "7", nil }

func tenants(route *routing.Router, _ *config.Config) {
	channels := &routing.Channels{}
	ofTenant(channels)
	route.Post("/tenants/{tenant}/broadcasting/auth", channels.Authorize)
}

// ofTenant registers the channels of a tenant, on a route that has its parameter.
func ofTenant(channel *routing.Channels) {
	channel.PrivateRequest("orders", func(r *web.Request) (bool, error) { return r.PathValue("tenant") == "7", nil })
}

// Orders registers a channel whose callback reads another parameter. Package authorized gives
// it to an application.
func Orders(channel *routing.Channels) {
	channel.PrivateRequest("orders.{id}", func(r *web.Request) (bool, error) {
		if r.PathValue("order") == "" {
			return false, nil
		}

		return r.PathValue("order") == "1", nil
	})
}

// Rooms reads the tenant, which a route may have. Package authorized gives it channels of
// its own, too.
func Rooms(channel *routing.Channels) {
	channel.PrivateRequest("rooms", func(r *web.Request) (bool, error) { return r.PathValue("tenant") == "7", nil })
}

// Invoices has no mistake.
func Invoices(channel *routing.Channels) {
	channel.PrivateRequest("invoices.{invoice}", func(r *web.Request) (bool, error) { return r.PathValue("invoice") == "1", nil })
}
