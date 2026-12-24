package blueprint

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

var (
	name    = "status"
	none    []string
	columns = []string{"user_id"}
)

func title(t T) *db.Column { return t.String("title") }

// define may be given to Alter too.
func define(t T) {
	t.Index()
	t.String("title").Change()
	t.Foreign("user_id")
}

func defined() (context.Context, string, func(T)) { return c, "posts", define }

func placed() (string, func(T)) { return "id", define }

func kept(t T) *db.ForeignKey { return t.Foreign("user_id") }

// Unsure are calls that the analyzer leaves alone, and that the framework
// refuses. The oracle doesn't run them.
var Unsure = []func() error{
	// The words hold a name that isn't a constant.
	func() error { return schema.Create(c, "posts", func(t T) { t.Enum(name) }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.String(name).Fixed() }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.String(name).Change() }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.ID().Change() }) },
	func() error { return schema.Create(c, name, func(t T) { t.Index() }) },
	func() error { return schema.Create(c, name, func(t T) { t.Foreign("user_id") }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.Foreign(name) }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.Foreign(columns...) }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.Foreign("user_id").Name(name) }) },
	func() error { return schema.Create(c, name, func(t T) { t.Foreign("user_id").Name("author") }) },

	// The slice may hold something.
	func() error { return schema.Create(c, "posts", func(t T) { t.Enum("status", none...) }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.Index(none...) }) },

	// The column isn't in the same expression.
	func() error {
		return schema.Create(c, "posts", func(t T) { a := t.String("title"); a.Fixed(); a.Change() })
	},
	func() error { return schema.Create(c, "posts", func(t T) { title(t).Fixed().Change() }) },

	// Who runs the function, and when, isn't known.
	func() error { return schema.Create(c, "posts", define) },
	func() error { return schema.Create(c, "posts", func(t T) { define(t) }) },
	func() error { return schema.Create(c, "posts", func(t T) { func() { t.Index() }() }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.After("id", define) }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.After(placed()) }) },
	func() error { return schema.Create(defined()) },

	// The blueprint has another name, or may be another one.
	func() error { return schema.Create(c, "posts", func(t T) { b := t; b.Index() }) },
	func() error { return schema.Create(c, "posts", func(t T) { table{t}.String("title").Change() }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.After("id", func(T) { t.Index() }) }) },

	// The foreign key is kept, and may be completed later.
	func() error { return schema.Create(c, "posts", func(t T) { _ = t.Foreign("user_id") }) },
	func() error {
		return schema.Create(c, "posts", func(t T) { key := t.Foreign("user_id"); key.CascadeOnDelete() })
	},
	func() error { return schema.Create(c, "posts", func(t T) { kept(t).CascadeOnDelete() }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.Foreign("user_id").References("") }) },
}
