// Package propfunc holds Inertia props that are functions: of the types that the
// framework calls, and of others, which fail the page.
package propfunc

import (
	"context"
	"sync"

	"go.laravel.com/broadcast"
	"go.laravel.com/inertia"
	"go.laravel.com/pagination"
	"go.laravel.com/web"
)

// Stats is what most of the functions load.
type Stats struct {
	Visits int
}

func load(context.Context) (Stats, error) { return Stats{1}, nil }

func loadFor(*web.Request) (Stats, error) { return Stats{1}, nil }

func count() int { return 1 }

// These each differ from what the framework calls in one thing.
func loadOnly(context.Context) Stats { return Stats{} }

func loadAlone() (Stats, error) { return Stats{}, nil }

func loadFault(context.Context) (Stats, *Fault) { return Stats{}, nil }

func loadScope(Scope) (Stats, error) { return Stats{}, nil }

func loadTwice(context.Context) (Stats, error, error) { return Stats{}, nil, nil }

func loadAny(...context.Context) (Stats, error) { return Stats{}, nil }

func loadPage(context.Context, int) (Stats, error) { return Stats{}, nil }

func loadBoth(context.Context) (Stats, bool) { return Stats{}, true }

func ping(context.Context) error { return nil }

// loadLater gives the function that loads.
func loadLater(*web.Request) func(context.Context) (Stats, error) { return load }

func loadCursor(context.Context) *pagination.CursorPaginator[Stats] { return nil }

// Store has a method that the framework calls, and one that it doesn't.
type Store struct{}

// Load is one that it calls.
func (Store) Load(context.Context) ([]Stats, error) { return nil, nil }

// Total is one that it doesn't.
func (Store) Total() int { return 1 }

// Loader is a type with the signature that the framework calls.
type Loader func(context.Context) (Stats, error)

// Counter is a type with another.
type Counter func() int

// Badge is a function that encodes itself.
type Badge func() int

// MarshalJSON writes what the function returns.
func (Badge) MarshalJSON() ([]byte, error) { return []byte("1"), nil }

// Ticket is one whose pointer does.
type Ticket func() int

// MarshalJSON writes a number.
func (*Ticket) MarshalJSON() ([]byte, error) { return []byte("1"), nil }

// Context is another name of context.Context, and Scope a type of its own.
type (
	Context = context.Context
	Scope   interface{ context.Context }
)

// Fault is an error of a type of its own.
type Fault struct{}

func (*Fault) Error() string { return "" }

// Moved is an event.
type Moved struct{}

// BroadcastOn names a channel.
func (Moved) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Public("moves")}
}

// Dashboard has a prop that is a method's value.
type Dashboard struct {
	Name  string `json:"name"`
	Total func() int
}

// Component names the page.
func (Dashboard) Component() string { return "Dashboard" }

// Board has one in a struct that it embeds.
type Board struct {
	Counts
}

// Team has one in a struct that isn't exported.
type Team struct {
	totals
}

// Component names the page.
func (Team) Component() string { return "Team" }

// Review has one that takes the request.
type Review struct {
	Stats func(*web.Request) (Stats, error) `json:"stats"`
}

// Component names the page.
func (Review) Component() string { return "Review" }

// Pool embeds a struct of another module.
type Pool struct {
	sync.Pool
}

// Component names the page.
func (*Pool) Component() string { return "Pool" }

// Tally embeds a function.
type Tally struct {
	Counter
}

// Component names the page.
func (Tally) Component() string { return "Tally" }

// Box has a field of its type argument.
type Box[T any] struct {
	Value T
}

// Component names the page.
func (Box[T]) Component() string { return "Box" }

// Pinged has a function that gives no value.
type Pinged struct {
	Ping func(context.Context) error
}

// Component names the page.
func (Pinged) Component() string { return "Pinged" }

// Loaded has the fields that the framework calls.
type Loaded struct {
	Total func(context.Context) (int, error)
	Stats func(context.Context) (Stats, error) `json:"stats"`
}

// Component names the page.
func (Loaded) Component() string { return "Loaded" }

// Counts is embedded.
type Counts struct {
	Posts func() int `json:"posts"`
}

type totals struct {
	Users func() int
	load  func() int
}

// Component names the page.
func (*Board) Component() string { return "Board" }

// Report has functions that are no props, that a page may lack, or that another
// field replaces.
type Report struct {
	Load    func(context.Context) (Stats, error)
	Ignored func() int `json:"-"`
	hidden  func() int
	*hiding
	Zero  func() int `json:"zero,omitzero"`
	Empty func() int `json:",omitempty"`
	Earlier
	Sum   int `json:"total"`
	Badge Badge
	Any   any
}

// Earlier has a function whose name a later field of the page takes.
type Earlier struct {
	Total func() int `json:"total"`
}

type hiding struct {
	Total func() int
}

// Component names the page.
func (Report) Component() string { return "Report" }

// Pages are handlers that each render a page.
var Pages = []func(*web.Request) *web.Response{
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"stats": loadFor}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(\*web\.Request\) \(propfunc\.Stats, error\): use a func\(context\.Context\) \(propfunc\.Stats, error\) instead$`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"total": Store{}.Total}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(\) int: use a func\(context\.Context\) \(int, error\) instead$`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"stats": loadOnly}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(context\.Context\) propfunc\.Stats: use a func\(context\.Context\) \(propfunc\.Stats, error\) instead$`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"stats": loadAlone}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(\) \(propfunc\.Stats, error\): use a func\(context\.Context\) \(propfunc\.Stats, error\) instead$`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"stats": loadFault}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(context\.Context\) \(propfunc\.Stats, \*propfunc\.Fault\): use a func\(context\.Context\) \(propfunc\.Stats, error\) instead$`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"stats": loadScope}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(propfunc\.Scope\) \(propfunc\.Stats, error\): use a func\(context\.Context\) \(propfunc\.Stats, error\) instead$`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"stats": loadAny}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(\.\.\.context\.Context\) \(propfunc\.Stats, error\): use a func\(context\.Context\) \(propfunc\.Stats, error\) instead$`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"stats": loadPage}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(context\.Context, int\) \(propfunc\.Stats, error\): use a func\(context\.Context\) \(propfunc\.Stats, error\) instead$`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"stats": loadTwice}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(context\.Context\) \(propfunc\.Stats, error, error\): use a func\(context\.Context\) \(propfunc\.Stats, error\) instead$`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"total": Counter(count)}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a propfunc\.Counter: use a func\(context\.Context\) \(int, error\) instead$`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", map[string]any{"total": count}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(\) int: use a func\(context\.Context\) \(int, error\) instead$`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"a": 1}, inertia.Props{"total": count}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(\) int: use a func\(context\.Context\) \(int, error\) instead$`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"board": inertia.Props{"totals": map[string]any{"posts": count}}}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(\) int: use a func\(context\.Context\) \(int, error\) instead$`
	},

	// Several values, none, and a function that gives a function have no fix.
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"stats": loadBoth}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(context\.Context\) \(propfunc\.Stats, bool\)$`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"ping": ping}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(context\.Context\) error$`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"stats": loadLater}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(\*web\.Request\) func\(context\.Context\) \(propfunc\.Stats, error\)$`
	},

	// The functions that make a prop.
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"total": inertia.Always(count)}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(\) int: use a func\(context\.Context\) \(int, error\) instead$`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"total": inertia.Merge(count).MatchOn("id")}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(\) int: use a func\(context\.Context\) \(int, error\) instead$`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"total": inertia.DeepMerge(count)}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(\) int: use a func\(context\.Context\) \(int, error\) instead$`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"total": inertia.Once(count)}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(\) int: use a func\(context\.Context\) \(int, error\) instead$`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"total": inertia.Live(count, Moved{})}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(\) int: use a func\(context\.Context\) \(int, error\) instead$`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"stats": inertia.Scroll(loadCursor)}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(context\.Context\) \*pagination\.CursorPaginator\[example\.com/app/web/propfunc\.Stats\]: use a func\(context\.Context\) \(\*pagination\.CursorPaginator\[example\.com/app/web/propfunc\.Stats\], error\) instead$`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"total": inertia.Scroll(count)}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(\) int$`
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"ping": inertia.Scroll(ping)}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(context\.Context\) error$`
	},
	func(r *web.Request) *web.Response {
		inertia.Share(r, "total", count) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(\) int: use a func\(context\.Context\) \(int, error\) instead$`

		return inertia.Render("Dashboard")
	},
	func(r *web.Request) *web.Response {
		inertia.Share(r, "auth", inertia.Props{"total": count}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(\) int: use a func\(context\.Context\) \(int, error\) instead$`

		return inertia.Render("Dashboard")
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"auth": inertia.Always(map[string]any{"total": count})}) // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(\) int: use a func\(context\.Context\) \(int, error\) instead$`
	},

	// The fields of a page.
	func(*web.Request) *web.Response {
		return inertia.RenderPage(Dashboard{Total: count}) // want `^a page with this propfunc\.Dashboard fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and its field Total is a func\(\) int: declare Total of propfunc\.Dashboard as func\(context\.Context\) \(int, error\)$`
	},
	func(*web.Request) *web.Response {
		return inertia.RenderPage(Dashboard{}) // want `^a page with this propfunc\.Dashboard fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and its field Total is a func\(\) int: declare Total of propfunc\.Dashboard as func\(context\.Context\) \(int, error\)$`
	},
	func(*web.Request) *web.Response {
		return inertia.RenderPage(&Board{}) // want `^a page with this propfunc\.Board fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and its field Posts is a func\(\) int: declare Posts of propfunc\.Counts as func\(context\.Context\) \(int, error\)$`
	},
	func(*web.Request) *web.Response {
		return inertia.RenderPage(Team{}) // want `^a page with this propfunc\.Team fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and its field Users is a func\(\) int: declare Users of propfunc\.totals as func\(context\.Context\) \(int, error\)$`
	},
	func(*web.Request) *web.Response {
		return inertia.RenderPage(Review{}) // want `^a page with this propfunc\.Review fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and its field Stats is a func\(\*web\.Request\) \(propfunc\.Stats, error\): declare Stats of propfunc\.Review as func\(context\.Context\) \(propfunc\.Stats, error\)$`
	},

	// These fields have no fix: another module declares the first, the others are embedded,
	// or of a type argument, or give no value.
	func(*web.Request) *web.Response {
		return inertia.RenderPage(&Pool{}) // want `^a page with this propfunc\.Pool fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and its field New is a func\(\) interface {}$`
	},
	func(*web.Request) *web.Response {
		return inertia.RenderPage(Tally{}) // want `^a page with this propfunc\.Tally fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and its field Counter is a propfunc\.Counter$`
	},
	func(*web.Request) *web.Response {
		return inertia.RenderPage(Box[func() int]{}) // want `^a page with this propfunc\.Box\[func\(\) int\] fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and its field Value is a func\(\) int$`
	},
	func(*web.Request) *web.Response {
		return inertia.RenderPage(Pinged{}) // want `^a page with this propfunc\.Pinged fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and its field Ping is a func\(context\.Context\) error$`
	},

	// The framework calls these, or they encode, or another prop replaces them.
	func(r *web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"stats": loadLater(r)})
	},
	func(*web.Request) *web.Response {
		return inertia.RenderPage(Loaded{func(context.Context) (int, error) { return 1, nil }, load})
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"total": count, "a": 1}, inertia.Props{"total": 1})
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"stats": load, "list": Store{}.Load, "loader": Loader(load), "total": count()})
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{
			"func":  inertia.Func(func(context.Context) (any, error) { return 1, nil }),
			"alias": func(Context) (int, error) { return 1, nil },
			"any":   func(context.Context) (any, error) { return 1, nil },
		})
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"badge": Badge(count), "ticket": Ticket(count), "nothing": nil})
	},
	func(*web.Request) *web.Response {
		return inertia.Render("Dashboard", inertia.Props{"stats": inertia.Always(load), "later": inertia.Defer(load), "live": inertia.Live(load, Moved{})})
	},
	func(r *web.Request) *web.Response {
		inertia.Share(r, "stats", load)

		return inertia.RenderPage(Report{Load: load})
	},
}

// Shares are middleware that share props with every page.
var Shares = []inertia.Middleware{
	{Share: func(*web.Request) (inertia.Props, error) {
		return inertia.Props{"total": count}, nil // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(\) int: use a func\(context\.Context\) \(int, error\) instead$`
	}},
	{Share: share},
	{Share: func(*web.Request) (inertia.Props, error) {
		_ = func() (inertia.Props, error) { return inertia.Props{"total": count}, nil }

		return inertia.Props{"stats": load}, nil
	}},
}

// Method is a middleware whose Share is a method.
var Method = inertia.Middleware{RootID: "root", Share: Store{}.Share}

func share(*web.Request) (inertia.Props, error) {
	return inertia.Props{"stats": loadFor}, nil // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a func\(\*web\.Request\) \(propfunc\.Stats, error\): use a func\(context\.Context\) \(propfunc\.Stats, error\) instead$`
}

// Share is a method that a middleware takes.
func (Store) Share(r *web.Request) (inertia.Props, error) {
	if r == nil {
		return nil, nil
	}

	return inertia.Props{"total": Counter(count)}, nil // want `^a page with this prop fails to render, since Laravel calls only a func\(context\.Context\) \(T, error\), and this is a propfunc\.Counter: use a func\(context\.Context\) \(int, error\) instead$`
}
