// Package blog holds handlers whose routes are in package sites.
package blog

import (
	"go.laravel.com/model"
	"go.laravel.com/web"
)

// A Post has the ID 1.
type Post struct{ ID int64 }

func found[T any](_ T, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}

	return web.Text("found")
}

// Show shows a post.
func Show(r *web.Request) *web.Response { return found(model.FromRoute[Post](r)) }

// Edit is on a route whose prefix has the area.
func Edit(r *web.Request) *web.Response {
	if r.PathValue("area") == "none" {
		return web.Text("none")
	}

	return found(r.PathInt("post"))
}

// Find finds the post of a request, for the handlers of other packages.
func Find(r model.Request) (Post, error) { return model.FromRoute[Post](r) }

// Draft is on a route of a function that no application is given.
func Draft(r *web.Request) *web.Response { return found(model.FromRoute[Post](r)) }

// Print is on two routes, of two packages, and one has the post.
func Print(r *web.Request) *web.Response {
	if post := r.PathValue("post"); len(post) > 5 {
		return web.Text("long")
	}

	return web.Text("print")
}

// Banner is on a route whose parameter has the name of the package.
func Banner(r *web.Request) *web.Response { return found(r.PathInt("id")) }

// Feed is on a route of a router that package mounts makes.
func Feed(r *web.Request) *web.Response { return found(model.FromRoute[Post](r)) }
