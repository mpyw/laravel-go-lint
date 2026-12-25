// Package sites registers the handlers of package blog. It doesn't show where the routers that
// its functions are given come from, so the reports are in package mounts.
package sites

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/route/handled/blog"
)

// Posts is given to an application.
func Posts(route *routing.Router, _ *config.Config) {
	route.Get("/posts/{id}", blog.Show)
	admin(route.Prefix("/in/{area}"))
}

func admin(route *routing.Router) {
	route.Get("/posts/{id}/edit", blog.Edit)
}

// Lines is too. Its handler calls a function of package blog.
func Lines(route *routing.Router, _ *config.Config) {
	route.Get("/lines/{id}", line)
}

func line(r *web.Request) *web.Response {
	post, err := blog.Find(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(post)
}

// Print is one of the two functions that register the handler Print.
func Print(route *routing.Router, _ *config.Config) {
	route.Get("/print", blog.Print)
}

// Drafts is given to an application only in a test.
func Drafts(route *routing.Router, _ *config.Config) {
	route.Get("/drafts/{id}", blog.Draft)
}

// Feed is given a router that has nothing of an application.
func Feed(route *routing.Router) {
	route.Get("/feed/{id}", blog.Feed)
}

// Shared is given a router by two packages.
func Shared(route *routing.Router) {
	route.Get("/shared", func(r *web.Request) *web.Response { return web.Text("shared " + r.PathValue("area")) })
}

// Area gives Shared a router with an area.
func Area(route *routing.Router, _ *config.Config) {
	Shared(route.Prefix("/in/{area}"))
}
