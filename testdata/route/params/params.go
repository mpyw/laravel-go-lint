// Package params holds the cases of the parameters of a named route's URL
// that the routeurl analyzer checks. A case builds the URL of a route. The
// oracle runs each with routes of no parameter, of one, and of several, since
// the analyzer doesn't know the route: a case with a want must fail with it
// for each of them.
package params

import (
	"context"
	"time"

	"go.laravel.com/urls"
	"go.laravel.com/web"
)

// A Case builds the URL of the route name, with the application of ctx, or
// with g.
type Case = func(ctx context.Context, g *urls.Generator, name string) (string, error)

// Send answers a request with a response, and returns where it redirects to,
// or the error that turned it into a 500. The oracle sets it.
var Send func(*web.Response) (string, error)

type (
	text = string
	key  string
	// site has the methods of the generator that it embeds.
	site struct{ *urls.Generator }
	// Post is a model.
	Post struct{ ID int64 }
)

const (
	year     = "year"
	post key = "post"
)

var (
	id     int64 = 7
	tab          = "tab"
	expiry       = time.Now().Add(time.Hour)
)

// Counts are the cases of names and values that aren't in pairs.
var Counts = []Case{
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, "post", 1, "tab") // want `give the parameters as names and values in pairs, or as one urls\.Params`
	},
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.SignedRoute(ctx, name, "post", id, "tab") // want `give the parameters as names and values in pairs, or as one urls\.Params`
	},
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.TemporarySignedRoute(ctx, name, time.Hour, "post", id, "tab") // want `give the parameters as names and values in pairs, or as one urls\.Params`
	},
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.TemporarySignedRouteUntil(ctx, name, expiry, "post", id, "tab") // want `give the parameters as names and values in pairs, or as one urls\.Params`
	},
	func(_ context.Context, g *urls.Generator, name string) (string, error) {
		return g.Route(name, "post", id, "tab") // want `give the parameters as names and values in pairs, or as one urls\.Params`
	},
	func(_ context.Context, g *urls.Generator, name string) (string, error) {
		return g.SignedRoute(name, "post", id, "tab") // want `give the parameters as names and values in pairs, or as one urls\.Params`
	},
	func(_ context.Context, g *urls.Generator, name string) (string, error) {
		return g.TemporarySignedRoute(name, time.Hour, "post", id, "tab") // want `give the parameters as names and values in pairs, or as one urls\.Params`
	},
	func(_ context.Context, g *urls.Generator, name string) (string, error) {
		return g.TemporarySignedRouteUntil(name, expiry, "post", id, "tab") // want `give the parameters as names and values in pairs, or as one urls\.Params`
	},
	func(_ context.Context, _ *urls.Generator, name string) (string, error) {
		return Send(web.RedirectRoute(name, "post", id, "tab")) // want `give the parameters as names and values in pairs, or as one urls\.Params`
	},

	// The generator of a method expression, or of a struct that embeds one.
	func(_ context.Context, g *urls.Generator, name string) (string, error) {
		return (*urls.Generator).Route(g, name, "post", id, "tab") // want `give the parameters as names and values in pairs, or as one urls\.Params`
	},
	func(_ context.Context, g *urls.Generator, name string) (string, error) {
		return site{g}.Route(name, "post", id, "tab") // want `give the parameters as names and values in pairs, or as one urls\.Params`
	},

	// A string in a variable is one too, and so is an alias of the type.
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return (urls.Route)(ctx, name, tab, id, "page") // want `give the parameters as names and values in pairs, or as one urls\.Params`
	},
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, text("tab"), id, year, 2026, "page") // want `give the parameters as names and values in pairs, or as one urls\.Params`
	},
	// The names are read after the count.
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, "post", id, 1) // want `give the parameters as names and values in pairs, or as one urls\.Params`
	},
	// A urls.Params counts only alone.
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, "post", id, urls.Params{"tab": "all"}) // want `give the parameters as names and values in pairs, or as one urls\.Params`
	},
}

// Names are the cases of a name that isn't a string.
var Names = []Case{
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, "post", id, 2, "tab") // want `the parameter name 2 isn't a string`
	},
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, "post", id, 'a', "tab") // want `the parameter name 97 isn't a string`
	},
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, "post", id, true, "tab") // want `the parameter name true isn't a string`
	},
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, "tab", id, (nil), id) // want `the parameter name <nil> isn't a string`
	},
	// A type defined as a string isn't string.
	func(_ context.Context, _ *urls.Generator, name string) (string, error) {
		return Send(web.RedirectRoute(name, "tab", "all", post, id)) // want `the parameter name post isn't a string`
	},
	func(_ context.Context, g *urls.Generator, name string) (string, error) {
		return (*urls.Generator).Route(g, name, "tab", "all", key("a b"), id) // want `the parameter name a b isn't a string`
	},
	func(_ context.Context, g *urls.Generator, name string) (string, error) {
		return g.SignedRoute(name,
			"post", id,
			2, "tab", // want `the parameter name 2 isn't a string`
		)
	},
	// The framework gives the first of two.
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, "post", id, tab, 1, 2, "page", 3, "order") // want `the parameter name 2 isn't a string`
	},
}

// Fine are parameters that some route takes.
var Fine = []Case{
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name)
	},
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, "post", id)
	},
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, "post", id, year, 2026, tab, nil)
	},
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.TemporarySignedRoute(ctx, name, time.Hour, urls.Params{"post": id})
	},
	func(_ context.Context, g *urls.Generator, name string) (string, error) {
		return (*urls.Generator).Route(g, name, "post", id)
	},
	// One value alone is that of the route's only parameter.
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, id)
	},
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.SignedRoute(ctx, name, "hello")
	},
	func(_ context.Context, _ *urls.Generator, name string) (string, error) {
		return Send(web.RedirectRoute(name, &Post{ID: 7}))
	},
	// The framework matches models to the route's parameters.
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, &Post{ID: 7}, &Comment{ID: 8})
	},
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, &Post{ID: 7}, &Comment{ID: 8}, &Reply{ID: 9})
	},
}

type (
	// Comment is a model.
	Comment struct{ ID int64 }
	// Reply is a model.
	Reply struct{ ID int64 }
)

// Depends are parameters that no route takes. The framework says so in other
// words for a route of several parameters, where it looks for models, so the
// analyzer leaves them alone.
var Depends = []Case{
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, 1, 2)
	},
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, 1, 2, 3)
	},
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, post, id)
	},
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, nil, id)
	},
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, urls.Params{"post": id}, "tab")
	},
}
