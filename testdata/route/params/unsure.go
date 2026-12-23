package params

import (
	"context"

	"go.laravel.com/urls"
)

// label prints in a way of its own.
type label string

// String is what fmt prints.
func (label) String() string { return "the label" }

// own has a method with the name of a generator's.
type own struct{}

func (own) Route(string, ...any) (string, error) { return "", nil }

// A router is any type with a Route of the generator's shape.
type router interface {
	Route(name string, params ...any) (string, error)
}

const ratio = 1e21

var (
	given      = []any{"post", 1, "tab"}
	either any = "tab"
	route      = urls.Route
)

func link() (context.Context, string, string, int, string) {
	return context.Background(), "posts.show", "post", 1, "tab"
}

// generic is given a name of any type of text. The framework takes only a
// string.
func generic[S ~string](ctx context.Context, name S) (string, error) {
	return urls.Route(ctx, "posts.show", "post", 1, name, "all")
}

// Unsure are calls that the analyzer leaves alone, though the framework
// refuses most of them. The oracle doesn't run them.
var Unsure = []Case{
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, given...)
	},
	func(context.Context, *urls.Generator, string) (string, error) { return urls.Route(link()) },

	// The value may be a string.
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, either, 1, "page")
	},
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, "post", 1, either, "all")
	},
	// It may not be one, and the framework then gives it first.
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, "post", 1, either, "all", 2, "page")
	},
	func(ctx context.Context, _ *urls.Generator, _ string) (string, error) {
		return generic(ctx, key("tab"))
	},

	// The framework's words hold a value that isn't known here.
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, "post", 1, id, "all")
	},
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, "post", 1, label("tab"), "all")
	},
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return urls.Route(ctx, name, "post", 1, ratio, "all")
	},

	// The function isn't known, or isn't the framework's.
	func(ctx context.Context, _ *urls.Generator, name string) (string, error) {
		return route(ctx, name, "post", 1, "tab")
	},
	func(_ context.Context, g *urls.Generator, name string) (string, error) {
		return router(g).Route(name, "post", 1, "tab")
	},
	func(_ context.Context, _ *urls.Generator, name string) (string, error) {
		return own{}.Route(name, "post", 1, "tab")
	},
}
