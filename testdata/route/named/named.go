// Package named holds the URLs of named routes that the routeurl analyzer
// compares with the routes, which this package registers itself. A case builds
// one URL. The oracle runs each with an application that has Package: a case
// with a want must fail with it, and one of Fine must not fail.
package named

import (
	"context"
	"time"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

// A Case builds a URL with the application of ctx.
type Case = func(ctx context.Context) (string, error)

// Send answers a request with a response, and returns where it redirects to,
// or the error that turned it into a 500. The oracle sets it.
var Send func(*web.Response) (string, error)

func show(*web.Request) *web.Response { return web.NoContent() }

// Package registers the routes on the application's router.
type Package struct{}

// Register gives the application each function that registers routes.
func (Package) Register(app *laravel.Registrar) error {
	app.Web(Web)
	app.Web(Package{}.settings)
	app.API(func(route *routing.Router, _ *config.Config) {
		route.Get("/teams/{team}", show).Name("api.teams.show")
	})
	app.Bare((hooks))
	app.Web(later)
	app.Web(scoped)
	app.Web(variable)

	return nil
}

// Web registers most of the routes.
func Web(route *routing.Router, _ *config.Config) {
	route.Get("/", show)
	route.Get("/posts", show).Name("posts.index")
	route.Get("/posts/{post}", show).Name("posts.show")
	route.Get("/posts/{post}/comments/{comment}", show).Name("comments.show")
	route.Get("/archive/{year}/{month?}", show).Name("archive")
	route.Get("/pages/{page?}", show).Name("pages")
	route.Get("/tags/{tag:slug?}", show).Name("tags")
	route.Get("/files/{path...}", show).Name("files")
	route.Get("/blog/{post:slug}", show).Name("blog.show")
	route.Get("/links/{link}/{expires}", show).Name("links.show")
	route.Domain("{team}.example.com").Get("/tabs/{tab}", show).Name("tabs.show")
	route.Get("/drafts/{draft}", show).Name("draft").Name("drafts.show")

	admin := route.Prefix("/admin/{area}").Name("admin.")
	admin.Get("/posts/{post}", show).Name("posts.edit")
	admin.Group(func(route *routing.Router) {
		route.Get("/", show).Name("home")
	})
	// The names of these end as those of others do.
	admin.Get("/lists", show).Name("lists.index")
	route.Get("/lists", show).Name("lists.index")
}

func (Package) settings(route *routing.Router, _ *config.Config) {
	route.Get("/settings/{setting}", show).Name("settings.show")
}

func hooks(route *routing.Router, _ *config.Config) {
	route.Post("/hooks/{hook}", show).Name("hooks.store")
}

// Mounted registers routes for a test, and for a program that may give their
// names a prefix, since it is in a list.
func Mounted(route *routing.Router, _ *config.Config) {
	route.Get("/mounted/{mount}", show).Name("mounted.show")
}

// Mounts are given a router by another package.
var Mounts = []func(*routing.Router, *config.Config){Mounted}

type (
	key string
	// label prints in a way of its own.
	label string
	// Post is a model.
	Post struct{ ID int64 }
	// Comment is a model.
	Comment struct{ ID int64 }
)

// String is what fmt prints.
func (label) String() string { return "the label" }

const (
	comments = "comments.show"
	comment  = "comment"
)

var (
	id     int64 = 7
	expiry       = time.Now().Add(time.Hour)
)

// Missing are the cases of a parameter that isn't given.
var Missing = []Case{
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "posts.show") // want `route "posts\.show": missing the "post" parameter`
	},
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "comments.show", "post", 1) // want `route "comments\.show": missing the "comment" parameter`
	},
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, comments, comment, id) // want `route "comments\.show": missing the "post" parameter`
	},
	// The framework gives the first of two.
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "comments.show") // want `route "comments\.show": missing the "post" parameter`
	},
	func(ctx context.Context) (string, error) {
		return urls.SignedRoute(ctx, "comments.show", "post", 1) // want `route "comments\.show": missing the "comment" parameter`
	},
	func(ctx context.Context) (string, error) {
		return urls.TemporarySignedRoute(ctx, "comments.show", time.Hour, "post", 1) // want `route "comments\.show": missing the "comment" parameter`
	},
	func(ctx context.Context) (string, error) {
		return urls.TemporarySignedRouteUntil(ctx, "comments.show", expiry, "post", 1) // want `route "comments\.show": missing the "comment" parameter`
	},
	func(context.Context) (string, error) {
		return Send(web.RedirectRoute("posts.show")) // want `route "posts\.show": missing the "post" parameter`
	},
	func(context.Context) (string, error) {
		return Send(web.RedirectRoute("comments.show", "post", &Post{ID: 7})) // want `route "comments\.show": missing the "comment" parameter`
	},

	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "comments.show", urls.Params{"post": id}) // want `route "comments\.show": missing the "comment" parameter`
	},
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "posts.show", (urls.Params{})) // want `route "posts\.show": missing the "post" parameter`
	},
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "posts.show", urls.Params{"post": ""}) // want `route "posts\.show": missing the "post" parameter`
	},

	// The framework takes nil and an empty text as no value.
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "posts.show", "post", nil) // want `route "posts\.show": missing the "post" parameter`
	},
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "posts.show", "post", "") // want `route "posts\.show": missing the "post" parameter`
	},
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "posts.show", "post", key("")) // want `route "posts\.show": missing the "post" parameter`
	},
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "posts.show", "post", 1, "post", nil) // want `route "posts\.show": missing the "post" parameter`
	},
	// A parameter that the route doesn't have goes to the query string.
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "posts.show", "id", 1) // want `route "posts\.show": missing the "post" parameter`
	},

	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "archive", "month", 12) // want `route "archive": missing the "year" parameter`
	},
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "files") // want `route "files": missing the "path" parameter`
	},
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "blog.show", "slug", "hello") // want `route "blog\.show": missing the "post" parameter`
	},
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "drafts.show") // want `route "drafts\.show": missing the "draft" parameter`
	},
	// The parameters of the path come before those of the domain.
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "tabs.show") // want `route "tabs\.show": missing the "tab" parameter`
	},
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "tabs.show", "tab", "all") // want `route "tabs\.show": missing the "team" parameter`
	},
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "admin.posts.edit", "post", 1) // want `route "admin\.posts\.edit": missing the "area" parameter`
	},
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "admin.home") // want `route "admin\.home": missing the "area" parameter`
	},
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "admin.lists.index") // want `route "admin\.lists\.index": missing the "area" parameter`
	},
	// Only a URL that expires has the parameter by itself.
	func(ctx context.Context) (string, error) {
		return urls.SignedRoute(ctx, "links.show", "link", 1) // want `route "links\.show": missing the "expires" parameter`
	},
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "links.show", "expires", 1) // want `route "links\.show": missing the "link" parameter`
	},

	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "settings.show") // want `route "settings\.show": missing the "setting" parameter`
	},
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "api.teams.show") // want `route "api\.teams\.show": missing the "team" parameter`
	},
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "hooks.store") // want `route "hooks\.store": missing the "hook" parameter`
	},
}

// Fine are URLs that the framework builds.
var Fine = []Case{
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "posts.index") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "posts.index", "page", 2) },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "posts.show", "post", id) },
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "comments.show", "comment", &Comment{ID: 8}, "post", &Post{ID: 7})
	},
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "comments.show", urls.Params{"post": id, "comment": 0})
	},
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "posts.show", "post", nil, "post", 1)
	},
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "posts.show", "post", label("")) },
	func(ctx context.Context) (string, error) {
		return Send(web.RedirectRoute("tabs.show", "team", "acme", "tab", "all"))
	},
	func(ctx context.Context) (string, error) {
		return urls.TemporarySignedRoute(ctx, "links.show", time.Hour, "link", 1)
	},

	func(ctx context.Context) (string, error) { return urls.Route(ctx, "archive", "year", 2026) },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "pages") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "tags", "tag", "") },
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "lists.index") },

	// One value alone is that of the route's only parameter, and models match
	// the parameters by their types.
	func(ctx context.Context) (string, error) { return urls.Route(ctx, "posts.show", id) },
	func(ctx context.Context) (string, error) {
		return urls.Route(ctx, "comments.show", &Post{ID: 7}, &Comment{ID: 8})
	},
}
