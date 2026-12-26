// Package unfilled holds pages that fail to render for a value that they are
// given: a scroll prop that isn't a page of items, and a schema with an empty
// value. The words of the reports are ours.
package unfilled

import (
	"context"

	"go.laravel.com/head"
	"go.laravel.com/head/jsonld"
	"go.laravel.com/inertia"
	"go.laravel.com/pagination"
	"go.laravel.com/web"
)

// Post is a row.
type Post struct {
	Title string `json:"title"`
}

// Pages is a page of items by value, whose method has a pointer receiver.
type Pages struct{}

// ScrollMetadata describes the page.
func (*Pages) ScrollMetadata() pagination.ScrollMetadata {
	return pagination.ScrollMetadata{PageName: "page"}
}

// Odd has a method of the name, with another result.
type Odd struct{}

// ScrollMetadata gives text.
func (Odd) ScrollMetadata() string { return "" }

// Job is a schema whose fields are all written.
type Job struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Tags        []string `json:"tags,omitzero"`
	Pay         *int     `json:"pay,omitempty"`
	Hidden      string   `json:"-"`
	Open        bool     `json:"open"`
	note        string
}

// SchemaType names the type.
func (Job) SchemaType() string { return "JobPosting" }

// Number is a schema with a field that can't be empty.
type Number struct {
	Count int    `json:"count"`
	Size  [1]int `json:"size"`
}

// SchemaType names the type.
func (Number) SchemaType() string { return "Thing" }

// Someone embeds its type's method from another package.
type Someone struct{ jsonld.Person }

// Typed computes its type.
type Typed struct {
	Name string `json:"name"`
}

// SchemaType names the type.
func (t Typed) SchemaType() string {
	name := "Person"

	return name
}

// Broken can't name its type.
type Broken struct{}

// SchemaType panics.
func (Broken) SchemaType() string { panic("no type") }

// Text writes itself.
type Text string

// MarshalText never gives an empty text.
func (t Text) MarshalText() ([]byte, error) { return []byte("-" + string(t)), nil }

// Listing has other empty values.
type Listing struct {
	Items []string
	By    map[string]string
}

// SchemaType names the type.
func (Listing) SchemaType() string { return "ItemList" }

// Contact has fields that write themselves, and one that is an interface.
type Contact struct {
	Code Text `json:"code"`
	Any  any  `json:"any"`
}

// SchemaType names the type.
func (Contact) SchemaType() string { return "ContactPoint" }

func scrolled(r *web.Request, items any) *web.Response {
	return inertia.Render("Feed", inertia.Props{"posts": inertia.Scroll(items)})
}

func merged(r *web.Request, s head.Schema) *web.Response {
	head.Merge(r, head.Head{Schemas: []head.Schema{s}})

	return inertia.Render("Feed")
}

func lazy[T any](items T) *web.Response {
	return inertia.Render("Feed", inertia.Props{"posts": inertia.Scroll(items)})
}

// The name of a type declared in a generic function isn't known.
func drafted[T any](r *web.Request) *web.Response {
	type draft struct {
		Typed
		Title string `json:"title"`
	}
	head.Merge(r, head.Head{Schemas: []head.Schema{draft{}, Broken{}}})

	return inertia.Render("Feed")
}

// Lazily is another name for a prop.
type Lazily = inertia.Prop

func loadedLater() *Lazily { return inertia.Always(&Pages{}) }

// Held is a schema whose value is of any type.
type Held struct {
	Value any `json:"value"`
}

// SchemaType names the type.
func (Held) SchemaType() string { return "Thing" }

// Word is a text without methods.
type Word string

// Mark writes itself with a method of its pointer.
type Mark string

// MarshalJSON never gives an empty text.
func (m *Mark) MarshalJSON() ([]byte, error) { return []byte(`"-"`), nil }

const unwritten Text = ""

// Cases are handlers that each render a page.
var Cases = []func(*web.Request) *web.Response{
	func(*web.Request) *web.Response {
		return inertia.Render("Feed", inertia.Props{"posts": inertia.Scroll([]Post{{}})}) // want `a page with this scroll prop fails to render, since a \[\]unfilled\.Post isn't a paginator: give inertia\.Scroll what a query's CursorPaginate returns`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Feed", inertia.Props{"posts": inertia.Scroll(Pages{})}) // want `a page with this scroll prop fails to render, since an unfilled\.Pages isn't a paginator: give inertia\.Scroll what a query's CursorPaginate returns`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Feed", inertia.Props{"posts": inertia.Scroll(&Odd{})}) // want `a page with this scroll prop fails to render, since a \*unfilled\.Odd isn't a paginator: give inertia\.Scroll what a query's CursorPaginate returns`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Feed", inertia.Props{"posts": inertia.Scroll(nil)}) // want `a page with this scroll prop fails to render, since nil isn't a paginator: give inertia\.Scroll what a query's CursorPaginate returns`
	},
	func(r *web.Request) *web.Response {
		head.Merge(r, head.Head{Schemas: []head.Schema{Job{Title: "x"}}}) // want `the page fails to render, since this unfilled\.Job leaves Description empty: set it, or tag it json:"description,omitzero"`

		return inertia.Render("Feed")
	},
	func(r *web.Request) *web.Response {
		head.Merge(r, head.Head{Schemas: []head.Schema{&Job{Title: "", Description: "x"}}}) // want `since this unfilled\.Job leaves Title empty: set it, or tag it json:"title,omitzero"`

		return inertia.Render("Feed")
	},
	func(r *web.Request) *web.Response {
		head.Merge(r, head.Head{Schemas: []head.Schema{Listing{By: map[string]string{"a": "b"}}}}) // want `since this unfilled\.Listing leaves Items empty: set it, or tag it json:",omitzero"`

		return inertia.Render("Feed")
	},
	func(r *web.Request) *web.Response {
		head.Merge(r, head.Head{Schemas: []head.Schema{Listing{[]string{"a"}, nil}}}) // want `since this unfilled\.Listing leaves By empty`

		return inertia.Render("Feed")
	},
	func(r *web.Request) *web.Response {
		head.Merge(r, head.Head{Schemas: []head.Schema{0: Contact{Code: "x"}}}) // want `since this unfilled\.Contact leaves Any empty`

		return inertia.Render("Feed")
	},

	func(r *web.Request) *web.Response {
		head.Merge(r, head.Head{Schemas: []head.Schema{Held{Value: Word("")}}}) // want `since this unfilled\.Held leaves Value empty`

		return inertia.Render("Feed")
	},

	// These render.
	func(*web.Request) *web.Response {
		return inertia.Render("Feed", inertia.Props{"posts": inertia.Scroll(loadedLater())})
	},
	func(r *web.Request) *web.Response {
		head.Merge(r, head.Head{Schemas: []head.Schema{Held{Value: Text("")}, Held{unwritten}, Held{Value: Mark("")}}})

		return inertia.Render("Feed")
	},
	func(*web.Request) *web.Response { return lazy(&Pages{}) },
	func(*web.Request) *web.Response {
		return inertia.Render("Feed", inertia.Props{"posts": inertia.Scroll(inertia.Always(&Pages{}))})
	},
	func(r *web.Request) *web.Response {
		head.Merge(r, head.Head{Title: "x", Schemas: []head.Schema{Number{}, Typed{Name: "x"}, Someone{jsonld.Person{Name: "x"}}}})

		return inertia.Render("Feed")
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Feed", inertia.Props{"posts": inertia.Scroll(&Pages{})})
	},
	func(r *web.Request) *web.Response {
		return inertia.Render("Feed", inertia.Props{"posts": inertia.Scroll(func(context.Context) (any, error) { return &Pages{}, nil })})
	},
	func(r *web.Request) *web.Response { return scrolled(r, &Pages{}) },
	func(r *web.Request) *web.Response {
		head.Merge(r, head.Head{Schemas: []head.Schema{Job{Title: "x", Description: "y"}}})

		return inertia.Render("Feed")
	},
	func(r *web.Request) *web.Response {
		head.Merge(r, head.Head{Schemas: []head.Schema{Contact{Any: 1}}})

		return inertia.Render("Feed")
	},
	func(r *web.Request) *web.Response {
		job := Job{Title: "x"}
		job.Description = "y"
		head.Merge(r, head.Head{Schemas: []head.Schema{job}})

		return inertia.Render("Feed")
	},
}

// Unsure are pages that the analyzer leaves alone. All fail: the schemas are
// given to another function, or merged before another call that may replace the
// response.
var Unsure = []func(*web.Request) *web.Response{
	func(r *web.Request) *web.Response {
		list := []head.Schema{Job{}}
		head.Merge(r, head.Head{Schemas: list})

		return inertia.Render("Feed")
	},
	func(r *web.Request) *web.Response { return drafted[int](r) },
	func(r *web.Request) *web.Response { return scrolled(r, []Post{{}}) },
	func(r *web.Request) *web.Response { return merged(r, Job{}) },
}
