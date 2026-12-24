// Package headprop holds Inertia props called head, the name of the prop that
// carries the page's head.
package headprop

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

const key = "head"

// Meta is what a page may take for its head.
type Meta struct {
	Title string `json:"title"`
}

// Post has a field that takes the name.
type Post struct {
	Title string
	Head  Meta `json:"head"`
}

// Component names the page.
func (Post) Component() string { return "Post" }

// Show has one whose name starts with it, in a struct that it embeds.
type Show struct {
	Tags
	Title string
}

// Tags is embedded.
type Tags struct {
	Title string `json:"head.title"`
}

// Component names the page.
func (*Show) Component() string { return "Show" }

// Plain has fields that only look like it.
type Plain struct {
	Head    Meta
	Heading string `json:"heading"`
	Maybe   *Meta  `json:"head,omitzero"`
	Hidden  Meta   `json:"-"`
	Named   Meta   `json:"-,"`
	Body    Post
	Post    `json:"post"`
}

// Component names the page.
func (Plain) Component() string { return "Plain" }

// Pages are handlers that each render a page.
var Pages = []func(*web.Request) *web.Response{
	func(*web.Request) *web.Response {
		return inertia.Render("Post", inertia.Props{"head": Meta{"Hello"}}) // want `the page prop "head" would replace the page's head, which Laravel sends as the prop "head": rename it`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Post", inertia.Props{"title": "Hello"}, map[string]any{"head.title": "Hello"}) // want `the page prop "head\.title" would replace the page's head, which Laravel sends as the prop "head": rename it`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Post", inertia.Props{key: nil}) // want `the page prop "head" would replace the page's head, which Laravel sends as the prop "head": rename it`
	},
	func(*web.Request) *web.Response {
		return inertia.RenderPage(Post{}) // want `the page prop "head" would replace the page's head, which Laravel sends as the prop "head": rename it`
	},
	func(*web.Request) *web.Response {
		return inertia.RenderPage(&Show{}) // want `the page prop "head\.title" would replace the page's head, which Laravel sends as the prop "head": rename it`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Post", inertia.Props{"head": 1}, inertia.Props{"title": 1}) // want `the page prop "head" would replace the page's head, which Laravel sends as the prop "head": rename it`
	},
	func(r *web.Request) *web.Response {
		inertia.Share(r, "head", Meta{"Hello"}) // want `inertia.Share: the shared prop "head" would replace the page's head, which Laravel sends as the prop "head": rename it`

		return inertia.Render("Post")
	},
	func(r *web.Request) *web.Response {
		inertia.Share(r, "head.title", "Hello") // want `inertia.Share: the shared prop "head\.title" would replace the page's head, which Laravel sends as the prop "head": rename it`

		return inertia.Render("Post")
	},

	// The framework takes these names.
	func(*web.Request) *web.Response {
		return inertia.Render("Post", inertia.Props{"Head": 1, "header": 1, "headline": 1, "page.head": 1, "": 1})
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Post", inertia.Props{"post": inertia.Props{"head": Meta{}}, "meta": map[string]any{"head.title": 1}})
	},
	func(r *web.Request) *web.Response {
		inertia.Share(r, "heads", 1)

		return inertia.RenderPage(Plain{})
	},
}

// Shares are middleware that share props with every page.
var Shares = []inertia.Middleware{
	{Share: func(*web.Request) (inertia.Props, error) {
		return inertia.Props{"head": Meta{"Hello"}}, nil // want `the shared prop "head" would replace the page's head, which Laravel sends as the prop "head": rename it`
	}},
	{Share: Share},
	{Share: func(*web.Request) (inertia.Props, error) {
		return inertia.Props{"Head": Meta{"Hello"}}, nil
	}},
}

// Share is a function that a middleware takes.
func Share(*web.Request) (inertia.Props, error) {
	return inertia.Props{"head.robots": "noindex"}, nil // want `the shared prop "head\.robots" would replace the page's head, which Laravel sends as the prop "head": rename it`
}

func nameOf() string { return "head" }

// Unsure are props that the analyzer leaves alone.
func Unsure(r *web.Request, keep func(inertia.Props)) (inertia.Props, error) {
	inertia.Share(r, nameOf(), 1)
	_ = inertia.Render("Post", inertia.Props{nameOf(): 1})
	keep(inertia.Props{"head": 1})
	_ = inertia.Middleware{Share: func(*web.Request) (inertia.Props, error) {
		// The request fails with the other error.
		return inertia.Props{"head": 1}, context.Canceled
	}}

	return inertia.Props{"head": 1}, nil
}
