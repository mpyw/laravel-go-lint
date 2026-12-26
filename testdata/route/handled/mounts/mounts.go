// Package mounts gives applications the routes of package sites, and those of its own packages.
package mounts

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/route/handled"
	"example.com/app/route/handled/blog"
	"example.com/app/route/handled/sites"
)

// Cases each send a request to a route of another package.
var Cases = []handled.Case{
	{Get: "/posts/1", Routes: func() laravel.Routes { return laravel.Routes{Web: sites.Posts} }}, // want `blog\.Edit always gets an empty "post" at example\.com/app/route/handled/blog/blog\.go:29, since its route GET /in/\{area\}/posts/\{id\}/edit at example\.com/app/route/handled/sites/sites\.go:20 has only \{area\} and \{id\}: read "id"$` `blog\.Show always gets an empty "post" at example\.com/app/route/handled/blog/blog\.go:21, since its route GET /posts/\{id\} at example\.com/app/route/handled/sites/sites\.go:15 has only \{id\}: pass "id" to FromRoute$`
	{Get: "/in/none/posts/1/edit", Routes: func() laravel.Routes { return laravel.Routes{Web: sites.Posts} }},
	{Get: "/lines/1", Routes: func() laravel.Routes { return laravel.Routes{Bare: sites.Lines} }}, // want `sites\.line always gets an empty "post" at example\.com/app/route/handled/blog/blog\.go:33, since its route GET /lines/\{id\} at example\.com/app/route/handled/sites/sites\.go:25 has only \{id\}$`
	{Get: "/print/1", Routes: func() laravel.Routes { return laravel.Routes{Web: sites.Print, Bare: print} }},
	{Get: "/blogs/1", At: "banner", Routes: func() laravel.Routes { return laravel.Routes{Web: Banner} }},
	{Get: "/shared", Routes: func() laravel.Routes { return laravel.Routes{Web: shared, Bare: sites.Area} }},
	{Get: "/feed/1", Routes: func() laravel.Routes {
		return laravel.Routes{Web: func(route *routing.Router, _ *config.Config) {
			own := routing.New()
			sites.Feed(own) // want `blog\.Feed always gets an empty "post" at example\.com/app/route/handled/blog/blog\.go:45, since its route GET /feed/\{id\} at example\.com/app/route/handled/sites/sites\.go:49 has only \{id\}$`
			handler, err := own.Handler()
			if err == nil {
				route.Get("/feed/{id}", handler)
			}
		}}
	}},
}

// Banner registers a handler of package blog.
func Banner(route *routing.Router, _ *config.Config) { route.Get("/blogs/{blog}", blog.Banner) } // want `blog\.Banner always gets an empty "id" at example\.com/app/route/handled/blog/blog\.go:42, since its route GET /blogs/\{blog\} has only \{blog\}: read "blog"$`

func print(route *routing.Router, _ *config.Config) { route.Get("/print/{post}", blog.Print) }

func shared(route *routing.Router, _ *config.Config) { sites.Shared(route) }

// Shop is a package of an application. It can't tell the prefix that the application gives the
// routes of its API.
type Shop struct{}

// Name names the package.
func (Shop) Name() string { return "shop" }

// Register registers the routes of the package.
func (s Shop) Register(app *laravel.Registrar) error {
	app.Web(s.routes)
	app.Bare(func(route *routing.Router, _ *config.Config) {
		route.Get("/bare/{id}", func(r *web.Request) *web.Response { return number(r.PathInt("post")) }) // want `the handler always gets an empty "post", since its route GET /bare/\{id\} has only \{id\}$`
	})
	app.API(func(route *routing.Router, _ *config.Config) {
		route.Get("/items/{id}", func(r *web.Request) *web.Response { return web.Text("item " + r.PathValue("post")) })
	})

	return nil
}

func (Shop) routes(route *routing.Router, _ *config.Config) {
	route.Get("/web/{id}", func(r *web.Request) *web.Response { return number(r.PathInt("web")) }) // want `the handler always gets an empty "web", since its route GET /web/\{id\} has only \{id\}: read "id"$`
}

func number(_ int64, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}

	return web.Text("found")
}

// Requests are the paths of requests to the routes of Shop, and whether each has a report.
var Requests = map[string]bool{"/bare/1": true, "/web/1": true, "/api/items/1": false}
