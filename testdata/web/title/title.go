// Package title holds handlers that merge a title template before they
// render an Inertia page.
package title

import (
	"context"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

const suffix = " | My App"

// Post is a page.
type Post struct {
	Title string
}

// Component names the page.
func (Post) Component() string { return "Post" }

func load(context.Context) (int, error) { return 1, nil }

func titled(r *web.Request) *web.Response {
	head.Merge(r, head.Head{TitleTemplate: "%s"})

	return nil
}

// visit is another name for a request.
type visit = web.Request

func retitled(r *visit) *web.Response {
	head.Merge(r, head.Head{TitleTemplate: "%s"})

	return nil
}

func noted(*web.Request, head.Head) {}

func propsOf(ctx context.Context) inertia.Props {
	head.Merge(ctx, head.Head{TitleTemplate: "%s"})

	return nil
}

// Pages are handlers that each render a page.
var Pages = []func(*web.Request) *web.Response{
	func(r *web.Request) *web.Response {
		head.Merge(r, head.Head{Title: "Hello", TitleTemplate: "My App"}) // want `the title template "My App" must hold %s once`

		return inertia.Render("Post", inertia.Props{"title": "Hello"})
	},
	func(r *web.Request) *web.Response {
		head.Merge(r, head.Head{TitleTemplate: "%s" + suffix + " %s"}) // want `the title template "%s \| My App %s" must hold %s once`

		return inertia.RenderPage(Post{})
	},
	func(r *web.Request) *web.Response {
		head.Merge(r, head.Head{TitleTemplate: "%s · My App"})
		head.Merge(r, head.Head{TitleTemplate: "{title} · My App"}) // want `the title template "{title} · My App" must hold %s once`
		name := "Hello"

		return inertia.Render("Post", inertia.Props{"title": name, "count": func(ctx context.Context) (int, error) { return load(ctx) }})
	},
	func(r *web.Request) *web.Response {
		if r.Method == "GET" {
			head.Merge(r, head.Head{TitleTemplate: "Get"}) // want `the title template "Get" must hold %s once`
			return inertia.Render("Post")
		}

		return nil
	},
	func(r *web.Request) *web.Response {
		switch r.Method {
		case "GET":
			head.Merge(r, head.Head{TitleTemplate: "Case"}) // want `the title template "Case" must hold %s once`
			return inertia.Render("Post")
		}

		return nil
	},
	func(r *web.Request) *web.Response {
		select {
		default:
			head.Merge(r, head.Head{TitleTemplate: "Select"}) // want `the title template "Select" must hold %s once`
			return inertia.Render("Post")
		}
	},

	// The framework takes these, or reads another.
	func(r *web.Request) *web.Response {
		head.Merge(r, head.Head{Title: "Hello", TitleTemplate: "%s" + suffix})

		return inertia.Render("Post")
	},
	func(r *web.Request) *web.Response {
		head.Merge(r, head.Head{Title: "100%", TitleTemplate: ""})

		return inertia.Render("Post")
	},
	func(r *web.Request) *web.Response {
		head.Merge(r, head.Head{TitleTemplate: "My App"})
		head.Merge(r, head.Head{TitleTemplate: "%s"})

		return inertia.Render("Post")
	},
	func(r *web.Request) *web.Response {
		head.Merge(r, head.Head{TitleTemplate: "My App"})
		if res := titled(r); res != nil {
			return res
		}

		return inertia.Render("Post")
	},
	func(r *visit) *web.Response {
		head.Merge(r, head.Head{TitleTemplate: "My App"})
		if res := retitled(r); res != nil {
			return res
		}

		return inertia.Render("Post")
	},
	func(r *web.Request) *web.Response {
		head.Merge(r, head.Head{TitleTemplate: "My App"})

		return inertia.Render("Post", propsOf(r.Context()))
	},
	func(r *web.Request) *web.Response {
		head.Merge(r, head.Head{TitleTemplate: "My App"})

		return web.Text("Hello")
	},
	func(r *web.Request) *web.Response {
		merge := func() { head.Merge(r, head.Head{TitleTemplate: "%s"}) }
		head.Merge(r, head.Head{TitleTemplate: "My App"})
		merge()

		return inertia.Render("Post")
	},
	func(r *web.Request) *web.Response {
		head.Merge(r, head.Head{TitleTemplate: "My App"})
		func() { head.Merge(r, head.Head{TitleTemplate: "%s"}) }()

		return inertia.Render("Post")
	},
	func(r *web.Request) *web.Response {
		noted(r, head.Head{TitleTemplate: "My App"})

		return inertia.Render("Post")
	},
}

// Defaults may be a layer that no page shows.
var Defaults = head.Config{Defaults: head.Head{TitleTemplate: "My App"}}

func pair(r *web.Request) (context.Context, head.Head) { return r, head.Head{TitleTemplate: "My App"} }

func both(r *web.Request) (*web.Response, error) {
	head.Merge(r, head.Head{TitleTemplate: "My App"})

	return inertia.Render("Post"), nil
}

// Unsure are merges that the analyzer leaves alone. Some fail.
func Unsure(r *web.Request, done chan int, title string) *web.Response {
	h := head.Head{TitleTemplate: "My App"}
	switch title {
	case "variable":
		head.Merge(r, h)
		return inertia.Render("Post")
	case "computed":
		head.Merge(r, head.Head{TitleTemplate: title})
		return inertia.Render("Post")
	case "pair":
		head.Merge(pair(r))
		return inertia.Render("Post")
	case "view":
		head.Merge(r, head.Head{TitleTemplate: "My App"})
		return web.View("post", nil)
	case "response":
		head.Merge(r, head.Head{TitleTemplate: "My App"})
		res := inertia.Render("Post")
		return res
	case "later":
		head.Merge(r, head.Head{TitleTemplate: "My App"})
	}
	select {
	case <-done:
		head.Merge(r, head.Head{TitleTemplate: "My App"})
		done <- 1
	default:
	}
	_, _ = both(r)

	return inertia.Render("Post")
}
