package propfunc

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"example.com/app/web/headprop"
)

// Lent embeds a pointer, which gives no props when it is nil.
type Lent struct {
	*Counts
	Total func() int
}

// Component names the page.
func (Lent) Component() string { return "Lent" }

// Held embeds a struct that embeds one.
type Held struct {
	Lent
	Sum func() int
}

// List is a page that isn't a struct, which the framework refuses.
type List []func() int

// Component names the page.
func (List) Component() string { return "List" }

type server struct {
	share func(*web.Request) (inertia.Props, error)
}

func pair() (string, inertia.Props) { return "Dashboard", inertia.Props{"total": count} }

func triple(r *web.Request) (*web.Request, string, any) { return r, "total", count }

func page(props inertia.Props) *web.Response { return inertia.Render("Dashboard", props) }

func of[T any](load func(T) (Stats, error)) *web.Response {
	return inertia.Render("Dashboard", inertia.Props{"stats": load})
}

// Unsure are renders that the analyzer leaves alone. Most fail.
func Unsure(r *web.Request, s server, shown inertia.Page, given ...inertia.Props) []*web.Response {
	props := inertia.Props{"total": count}
	var value any = count
	inertia.Share(triple(r))
	_ = []inertia.Middleware{{Share: s.share}, {Share: s.handler()}, {Share: nil}, {Share: headprop.Share}}
	// The first middleware with this function has its report.
	_ = inertia.Middleware{Share: share}
	_ = server{share: func(*web.Request) (inertia.Props, error) { return inertia.Props{"total": count}, nil }}
	_ = inertia.Middleware{Share: func(*web.Request) (inertia.Props, error) {
		return inertia.Props{"total": count}, context.Canceled
	}}
	_ = inertia.Middleware{Share: func(*web.Request) (inertia.Props, error) { return pageProps() }}

	return []*web.Response{
		inertia.Render("Dashboard", props),
		inertia.Render("Dashboard", given...),
		inertia.Render("Dashboard", []inertia.Props{{"total": count}}...),
		inertia.Render("Dashboard", inertia.Props{"total": value}),
		inertia.Render("Dashboard", inertia.Props{"totals": map[string]func() int{"posts": count}}),
		inertia.Render(pair()),
		inertia.RenderPage(shown),
		inertia.RenderPage(Report{Zero: count, Any: count}),
		inertia.RenderPage(Lent{}),
		inertia.RenderPage(Held{}),
		inertia.RenderPage(List{count}),
		page(inertia.Props{"total": count}),
		of(func(int) (Stats, error) { return Stats{}, nil }),
	}
}

func (server) handler() func(*web.Request) (inertia.Props, error) { return nil }

func pageProps() (inertia.Props, error) { return inertia.Props{"total": count}, nil }
