package online

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

type online struct{}

func (online) Online() {}

// Unsure are migrations that the analyzer leaves alone. The oracle doesn't run them.
func Unsure(outside bool, define func(T), run func(context.Context) error) []db.Migration {
	return []db.Migration{
		{"without_keys", func(c context.Context) error {
			return schema.Alter(c, "posts", func(t T) { t.Index("slug").Online() })
		}, false},
		{Name: "unknown", NoTransaction: outside, Run: func(c context.Context) error {
			return schema.Alter(c, "posts", func(t T) { t.Index("slug").Online() })
		}},
		{Name: "given", Run: run},
		{Name: "none"},
		{Name: "another_connection", Run: func(c context.Context) error {
			return schema.Alter(db.Connection(c, "reports"), "posts", func(t T) { t.Index("slug").Online() })
		}},
		{Name: "another_context", Run: func(c context.Context) error {
			c = db.Connection(c, "reports")
			return schema.Alter(c, "posts", func(t T) { t.Index("slug").Online() })
		}},
		{Name: "without_a_name", Run: func(context.Context) error {
			return schema.Alter(context.Background(), "posts", func(t T) { t.Index("slug").Online() })
		}},
		{Name: "blank", Run: func(_ context.Context) error {
			return schema.Alter(context.Background(), "posts", func(t T) { t.Index("slug").Online() })
		}},
		{Name: "later", Run: func(c context.Context) error {
			later := func() error { return schema.Alter(c, "posts", func(t T) { t.Index("slug").Online() }) }
			return later()
		}},
		{Name: "defined_elsewhere", Run: func(c context.Context) error { return schema.Alter(c, "posts", define) }},
		{Name: "builder", Run: func(c context.Context) error {
			return db.From(c).Schema().Alter(c, "posts", func(t T) { t.Index("slug").Online() })
		}},
		{Name: "in_a_variable", Run: func(c context.Context) error {
			return schema.Alter(c, "posts", func(t T) { index := t.Index("slug"); index.Online() })
		}},
		{Name: "another_blueprint", Run: func(c context.Context) error {
			return schema.Alter(c, "posts", func(t T) { t = new(schema.Blueprint); t.Index("slug").Online() })
		}},
		{Name: "a_blueprint_of_its_own", Run: func(c context.Context) error {
			return schema.Alter(c, "posts", func(t T) { new(schema.Blueprint).Index("slug").Online(); online{}.Online() })
		}},
		{Name: "in_a_closure", Run: func(c context.Context) error {
			return schema.Alter(c, "posts", func(t T) { _ = func() { t.Index("slug").Online() } })
		}},
		{Name: "returned_early", Run: func(c context.Context) (err error) {
			return
		}},
	}
}
