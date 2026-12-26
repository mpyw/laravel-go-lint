// Package shape holds pages that the framework refuses before it renders them:
// a page that isn't a struct, and a schema without a type. The oracle runs each
// case and holds its failure to the case's want.
package shape

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

// Rows is a page that isn't a struct.
type Rows []string

// Component names the page.
func (Rows) Component() string { return "Rows" }

// Name is another one.
type Name string

// Component names the page.
func (Name) Component() string { return "Name" }

// Lazy is a page that isn't a struct, whose method has a pointer receiver.
type Lazy []string

// Component names the page.
func (*Lazy) Component() string { return "Lazy" }

// Post is a struct.
type Post struct {
	Title string `json:"title"`
}

// Component names the page.
func (Post) Component() string { return "Post" }

// Blank is a schema without a type.
type Blank struct {
	Title string `json:"title"`
}

// SchemaType names no type.
func (Blank) SchemaType() string { return " " }

const none = ""

// Draft is another one, of a pointer.
type Draft struct{ Title string }

// SchemaType names no type.
func (*Draft) SchemaType() string { return none }

// Pages are handlers that each render a page.
var Pages = []func(*web.Request) *web.Response{
	func(*web.Request) *web.Response {
		return inertia.RenderPage(Rows{}) // want `RenderPage needs a struct Page, not shape\.Rows`
	},
	func(*web.Request) *web.Response {
		return inertia.RenderPage(&Rows{}) // want `RenderPage needs a struct Page, not \*shape\.Rows`
	},
	func(*web.Request) *web.Response {
		return inertia.RenderPage(Name("x")) // want `RenderPage needs a struct Page, not shape\.Name`
	},
	func(r *web.Request) *web.Response {
		head.Merge(r, head.Head{Schemas: []head.Schema{Blank{Title: "x"}}}) // want `a shape\.Blank schema has an empty @type`

		return inertia.Render("Post")
	},
	func(r *web.Request) *web.Response {
		head.Merge(r, head.Head{Schemas: []head.Schema{&Draft{Title: "x"}}}) // want `a \*shape\.Draft schema has an empty @type`

		return inertia.Render("Post")
	},

	// The page is a struct, or a nil pointer, which gives no props.
	func(*web.Request) *web.Response { return inertia.RenderPage(Post{}) },
	func(*web.Request) *web.Response { return inertia.RenderPage(&Post{}) },
	func(*web.Request) *web.Response {
		var none *Lazy

		return inertia.RenderPage(none)
	},
}

// Unsure are renders that the analyzer leaves alone. All fail: a nil page panics
// before the framework looks at its type.
func Unsure(page inertia.Page, rows *Lazy) []*web.Response {
	return []*web.Response{inertia.RenderPage(page), inertia.RenderPage(rows), inertia.RenderPage(nil), inertia.RenderPage((nil))}
}
