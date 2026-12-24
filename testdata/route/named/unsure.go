package named

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

// later registers routes that its statements don't show whole.
func later(route *routing.Router, cfg *config.Config) {
	if cfg.App.Debug {
		route.Get("/previews/{preview}", show).Name("previews.show")
	}
	job := route.Get("/jobs/{job}", show)
	job.Name("jobs.show")
	route.Resource("photos", routing.Resource{Show: show})
	route.Singleton("/profiles/{profile}/", routing.Singleton{Edit: show})
	billing(route)
	ledger(route.Name("ledger."), cfg)
}

// ledger has the shape that an application takes, but later gives it a router.
func ledger(route *routing.Router, _ *config.Config) {
	route.Get("/entries/{entry}", show).Name("entries.show")
}

// Tried and Debug don't have it.
func Tried(route *routing.Router, _ *config.Config) error {
	route.Get("/tries/{try}", show).Name("tries.show")

	return nil
}

// Debug registers a route for another package.
func Debug(route *routing.Router, _ bool) {
	route.Get("/traces/{trace}", show).Name("traces.show")
}

// billing is given a router that may have a prefix of names.
func billing(route *routing.Router) {
	route.Get("/invoices/{invoice}", show).Name("invoices.show")
}

// scoped is given a router, and registers its route on another.
func scoped(route *routing.Router, _ *config.Config) {
	_, route = inner(route)
	route.Get("/scoped/{scope}", show).Name("scoped.show")
}

func inner(route *routing.Router) (string, *routing.Router) { return "inner.", route.Name("inner.") }

// variable is a function that the analyzer doesn't find.
var variable = func(route *routing.Router, _ *config.Config) {
	route.Get("/reports/{report}", show).Name("reports.show")
}

// None gives no function.
var None = laravel.Routes{nil, nil, "", nil, "", nil}

var (
	tab       = "tab"
	name      = "posts.show"
	given     = []any{"post", 1}
	params    = urls.Params{"post": 1}
	route     = urls.Route
	generator = &urls.Generator{Lookup: func(string) (urls.NamedRoute, bool) { return urls.NamedRoute{URI: "/"}, true }}
)

func link() (context.Context, string) { return context.Background(), "posts.show" }

func target() (string, string) { return "comments.show", "post" }

// Unsure are calls that the analyzer leaves alone, though the framework
// refuses most of them. The oracle doesn't run them.
var Unsure = []Case{
	// The route may not be registered, or not under this name.
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "previews.show") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "jobs.show") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "photos.show") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "profiles/{profile}.edit") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "invoices.show") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "entries.show") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "tries.show") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "traces.show") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "scoped.show") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "reports.show") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "mounted.show") },
	// Only a test registers it.
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "stubs.show") },
	// No route that the package shows has it.
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "posts.missing") },

	// The name or the parameters aren't known.
	func(ctx context.Context) (string, error) { return urls.Route(ctx, name) },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "comments.show", tab, 1) },
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "comments.show", urls.Params{tab: 1})
	},
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "comments.show", params) },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "comments.show", given...) },
	func(context.Context) (string, error) { return urls.Route(link()) },
	func(context.Context) (string, error) { return "", fmt.Errorf("%t", urls.Has(link())) },
	func(context.Context) (string, error) { return Send(web.RedirectRoute(target())) },
	func(ctx context.Context) (string, error) { return route(ctx, "comments.show", "post", 1) },

	// The framework says it in other words.
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "comments.show", 1) },
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "comments.show", map[string]any{"post": 1})
	},
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "comments.show", &Post{ID: 7}) },
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "comments.show", &Post{ID: 7}, &Post{ID: 8})
	},
	func(ctx context.Context) (string, error) {
		return urls.SignedRoute(ctx, "comments.show", "post", 1, "signature", "x")
	},
	func(ctx context.Context) (string, error) {
		return urls.TemporarySignedRoute(ctx, "comments.show", time.Hour, "post", 1, "expires", expiry)
	},
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "comments.show", key("post"), 1)
	},

	// The generator has routes of its own.
	func(context.Context) (string, error) { return generator.Route("comments.show", "post", 1) },
}
