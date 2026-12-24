// Package blueprint holds the cases of the calls of a table's blueprint that
// dbmigrate checks. The oracle runs each case of Columns, Helpers, Tables,
// Changes, and Keys.
package blueprint

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"example.com/app/database/operator"
)

// A Built is a query whose SQL the oracle asks for. A case here has created
// or altered its table already, and gives the error of that.
type Built = operator.Built

type done struct{ err error }

func (d done) ToSQL(context.Context) (string, []any, error) { return "", nil, d.err }

var c = context.Background()

// Use gives the cases the context to change their tables with.
func Use(ctx context.Context) { c = ctx }

func s() *db.SchemaBuilder { return db.From(c).Schema() }

// Ran runs a case, with a table users to alter and none called posts.
func Ran(run func() error) Built {
	for _, table := range []string{"posts", "users"} {
		if err := schema.DropIfExists(c, table); err != nil {
			return done{err}
		}
	}
	err := schema.Create(c, "users", func(t T) {
		t.ID()
		t.String("nickname").Nullable()
	})
	if err != nil {
		return done{err}
	}

	return done{run()}
}

// Created creates a table with the part that add gives it.
func Created(add func(T)) Built {
	return Ran(func() error { return schema.Create(c, "posts", add) })
}

// T keeps a case on one line, where its want is found.
type T = *schema.Blueprint

type (
	// table embeds a blueprint, whose methods it has.
	table struct{ *schema.Blueprint }
	// own has methods of its own by the blueprint's and the column's names.
	own struct{ t T }
	// builder embeds the schema builder.
	builder struct{ *db.SchemaBuilder }
)

func (o own) Enum(name string) *db.Column       { return o.t.Enum(name, "draft") }
func (o own) Fixed() own                        { return o }
func (o own) Change() own                       { return o }
func (o own) Index()                            { o.t.Index("id") }
func (o own) Foreign(name string) own           { return o }
func (o own) After(name string, add func(t T))  { add(new(schema.Blueprint)) }
func (o own) String(name string) *db.Column     { return o.t.Binary(name) }
func (o own) Create(_, _ string, _ func(T)) own { return o }

// Create isn't the schema's.
func Create(ctx context.Context, name string, define func(T)) error {
	return schema.Alter(ctx, name, define)
}

const (
	posts  = "posts"
	column = "status"
)

var plans = []string{"free", "paid"}

func named() (string, string) { return "status", "draft" }

// Columns are the cases whose words hold only a column's name.
var Columns = []func() error{
	func() error { return schema.Create(c, "posts", func(t T) { t.Enum("status") }) },                       // want "the enum column `status` needs at least one value"
	func() error { return schema.Alter(c, "users", func(t T) { t.Enum("status") }) },                        // want "the enum column `status` needs at least one value"
	func() error { return schema.Create(c, "posts", func(t T) { t.Enum(column).Nullable() }) },              // want "the enum column `status` needs at least one value"
	func() error { return schema.Create(c, "posts", func(t T) { t.Enum("status").Default("draft") }) },      // want "the enum column `status` needs at least one value"
	func() error { return schema.Create(c, "posts", func(t T) { table{t}.Enum("status") }) },                // want "the enum column `status` needs at least one value"
	func() error { return schema.Create(c, "posts", func(t T) { (*schema.Blueprint).Enum(t, "status") }) },  // want "the enum column `status` needs at least one value"
	func() error { return schema.Create(c, "posts", func(t T) { t.String("token").Fixed() }) },              // want "Fixed is for Binary columns, but `token` isn't one(?<hint> \\(for text of a fixed length, use Char without Fixed\\))$"
	func() error { return schema.Alter(c, "users", func(t T) { t.UUID("token").Fixed() }) },                 // want "Fixed is for Binary columns, but `token` isn't one$"
	func() error { return schema.Create(c, "posts", func(t T) { t.Char("token").Length(16).Fixed() }) },     // want "Fixed is for Binary columns, but `token` isn't one(?<hint> \\(remove Fixed: a Char column has a fixed length\\))$"
	func() error { return schema.Create(c, "posts", func(t T) { t.Enum("status", "draft").Fixed() }) },      // want "Fixed is for Binary columns, but `status` isn't one$"
	func() error { return schema.Create(c, "posts", func(t T) { (*db.Column).Fixed(t.String("token")) }) },  // want "Fixed is for Binary columns, but `token` isn't one(?<hint> \\(for text of a fixed length, use Char without Fixed\\))$"
	func() error { return schema.Create(c, "posts", func(t T) { func() { t.String("token").Fixed() }() }) }, // want "Fixed is for Binary columns, but `token` isn't one(?<hint> \\(for text of a fixed length, use Char without Fixed\\))$"
	func() error { return schema.Create(c, "posts", func(t T) { t.Enum("status", "draft") }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.Enum("status", plans...) }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.Enum(named()) }) },
	func() error { return schema.Create(c, "posts", func(t T) { own{t}.Enum("status") }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.Binary("token").Length(16).Fixed() }) },
	func() error { return schema.Create(c, "posts", func(t T) { own{t}.String("token").Fixed() }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.ID(); own{t}.Fixed() }) },

	// SQLite refuses the column first, as each database but some does.
	func() error { return schema.Create(c, "posts", func(t T) { t.Set("flags") }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.Vector("embedding", 0) }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.Set("flags", "a").Fixed() }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.Vector("embedding", 3).Fixed() }) },
}

// Helpers are the cases of a function that adds a part of a table, which is
// given to Create here. A report is at its method.
var Helpers = []func(T){
	func(t T) { t.Enum("status") }, // want "the enum column `status` needs at least one value"
	func(t T) {
		t.String("token").
			Length(16).
			Fixed(). // want "Fixed is for Binary columns, but `token` isn't one(?<hint> \\(for text of a fixed length, use Char without Fixed\\))$"
			Nullable()
	},
}

// Tables are the cases of an index without columns, whose words hold the
// table's name.
var Tables = []func() error{
	func() error { return schema.Create(c, "posts", func(t T) { t.Index() }) },                              // want "an index on `posts` needs at least one column"
	func() error { return schema.Create(c, "posts", func(t T) { t.Unique() }) },                             // want "an index on `posts` needs at least one column"
	func() error { return schema.Create(c, "posts", func(t T) { t.Primary() }) },                            // want "an index on `posts` needs at least one column"
	func() error { return schema.Alter(c, "users", func(t T) { t.Index() }) },                               // want "an index on `users` needs at least one column"
	func() error { return schema.Create(c, "posts", func(t T) { t.Unique().Name("slugs") }) },               // want "an index on `posts` needs at least one column"
	func() error { return schema.Create(c, posts, (func(t T) { (t).Index() })) },                            // want "an index on `posts` needs at least one column"
	func() error { return schema.Create(c, "posts", func(t T) { (*schema.Blueprint).Index(t) }) },           // want "an index on `posts` needs at least one column"
	func() error { return s().Create(c, "posts", func(t T) { t.Index() }) },                                 // want "an index on `posts` needs at least one column"
	func() error { return s().Alter(c, "users", func(t T) { t.Index() }) },                                  // want "an index on `users` needs at least one column"
	func() error { return builder{s()}.Alter(c, "users", func(t T) { t.Index() }) },                         // want "an index on `users` needs at least one column"
	func() error { return (*db.SchemaBuilder).Alter(s(), c, "users", func(t T) { t.Index() }) },             // want "an index on `users` needs at least one column"
	func() error { return schema.Alter(c, "users", func(t T) { t.After("id", func(t T) { t.Index() }) }) },  // want "an index on `users` needs at least one column"
	func() error { return schema.Alter(c, "users", func(t T) { t.After("id", func(u T) { u.Unique() }) }) }, // want "an index on `users` needs at least one column"

	func() error { return schema.Create(c, "posts", func(t T) { t.ID(); t.Index("id") }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.ID(); t.Index([]string{"id"}...) }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.ID(); t.String("slug").Index() }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.String("slug").Unique() }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.String("slug").Primary() }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.ID(); own{t}.Index() }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.ID(); t.Timestamps() }) },

	// SQLite has no such index, and says so first.
	func() error { return schema.Create(c, "posts", func(t T) { t.FullText() }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.SpatialIndex() }) },
}

// Changes are the cases of a column that changes in a table.
var Changes = []func() error{
	func() error { return schema.Create(c, "posts", func(t T) { t.String("title").Change() }) },               // want "the column `title` can't change in Create, which makes a new table: use Alter"
	func() error { return schema.Create(c, "posts", func(t T) { t.String("title").Nullable().Change() }) },    // want "the column `title` can't change in Create, which makes a new table: use Alter"
	func() error { return schema.Create(c, "posts", func(t T) { t.String("title").Change().Nullable() }) },    // want "the column `title` can't change in Create, which makes a new table: use Alter"
	func() error { return schema.Create(c, plans[0], func(t T) { t.String("title").Change() }) },              // want "the column `title` can't change in Create, which makes a new table: use Alter"
	func() error { return s().Create(c, "posts", func(t T) { t.String("title").Change() }) },                  // want "the column `title` can't change in Create, which makes a new table: use Alter"
	func() error { return s().Create(c, "a", func(t T) { t.After("", func(t T) { t.Text("c").Change() }) }) }, // want "the column `c` can't change in Create, which makes a new table: use Alter"

	func() error { return schema.Alter(c, "users", func(t T) { t.String("nickname").Change() }) },
	func() error { return s().Alter(c, "users", func(t T) { t.Text("nickname").Change() }) },
	func() error { return Create(c, "users", func(t T) { t.String("nickname").Change() }) },
	func() error { return schema.Create(c, "posts", func(t T) { t.ID(); own{t}.Change() }) },
	func() error {
		return schema.Create(c, "posts", func(t T) { t.ID(); own{t}.Create("", "", func(t T) { t.String("title").Change() }) })
	},
	func() error {
		return schema.Create(c, "posts", func(t T) { t.ID(); own{t}.After("", func(t T) { t.String("title").Change() }) })
	},
	func() error { return schema.Create(c, "posts", func(T) {}) },

	// The column is of another blueprint, whose Alter changes it.
	func() (err error) {
		return schema.Alter(c, "users", func(t T) { err = schema.Create(c, "posts", func(p T) { p.ID(); t.String("nickname").Change() }) })
	},
	func() (err error) {
		return schema.Alter(c, "users", func(t T) {
			err = schema.Create(c, "posts", func(p T) { p.ID(); p = t; p.String("nickname").Change() })
		})
	},
	func() (err error) {
		return schema.Create(c, "posts", func(p T) { p.ID(); err = schema.Alter(c, "users", func(t T) { t.String("nickname").Change() }) })
	},

	// SQLite refuses the column first.
	func() error { return schema.Create(c, "posts", func(t T) { t.Set("flags", "a").Change() }) },
}

// Keys are the cases of a foreign key.
var Keys = []func() error{
	func() error { return schema.Create(c, "posts", func(t T) { t.Foreign("user_id") }) },                     // want "the foreign key `posts_user_id_foreign` references no table: call References or Constrained"
	func() error { return schema.Alter(c, "users", func(t T) { t.Foreign("team_id") }) },                      // want "the foreign key `users_team_id_foreign` references no table: call References or Constrained"
	func() error { return schema.Create(c, "posts", func(t T) { t.Foreign("team_id", "user_id") }) },          // want "the foreign key `posts_team_id_user_id_foreign` references no table: call References or Constrained"
	func() error { return schema.Create(c, "posts", func(t T) { t.Foreign() }) },                              // want "the foreign key `posts__foreign` references no table: call References or Constrained"
	func() error { return schema.Create(c, "Blog.old-posts", func(t T) { t.Foreign("userID") }) },             // want "the foreign key `blog_old_posts_userid_foreign` references no table: call References or Constrained"
	func() error { return s().Create(c, "a", func(t T) { t.Foreign("b").CascadeOnDelete().Deferrable() }) },   // want "the foreign key `a_b_foreign` references no table: call References or Constrained"
	func() error { return schema.Create(c, "posts", func(t T) { t.Foreign("user_id").Name("Author") }) },      // want "the foreign key `Author` references no table: call References or Constrained"
	func() error { return s().Create(c, "a", func(t T) { t.Foreign("b").Name("c").Deferrable().Name("d") }) }, // want "the foreign key `d` references no table: call References or Constrained"
	func() error { return s().Create(c, "posts", func(t T) { (t.Foreign("user_id")).CascadeOnDelete() }) },    // want "the foreign key `posts_user_id_foreign` references no table: call References or Constrained"
	func() error { return s().Create(c, "a", func(t T) { (*db.ForeignKey).Deferrable(t.Foreign("b")) }) },     // want "the foreign key `a_b_foreign` references no table: call References or Constrained"
	func() error { return s().Alter(c, "users", func(t T) { t.After("id", func(t T) { t.Foreign("b") }) }) },  // want "the foreign key `users_b_foreign` references no table: call References or Constrained"

	func() error {
		return schema.Create(c, "posts", func(t T) { t.ForeignID("user_id"); t.Foreign("user_id").References("users") })
	},
	func() error {
		return schema.Create(c, "posts", func(t T) { t.ForeignID("user_id"); t.Foreign("user_id").CascadeOnDelete().References("users", "id") })
	},
	func() error {
		return schema.Create(c, "posts", func(t T) { t.ForeignID("user_id"); t.Foreign("user_id").References("users").CascadeOnDelete() })
	},
	func() error {
		return schema.Create(c, "posts", func(t T) { t.ForeignID("user_id").Constrained().CascadeOnDelete() })
	},
	func() error {
		return schema.Create(c, "posts", func(t T) { t.ForeignID("author_id").References("users").Name("author") })
	},
	func() error { return schema.Create(c, "posts", func(t T) { t.ForeignID("user_id") }) },
	func() error {
		return schema.Create(c, "posts", func(t T) { t.ForeignID("user_id"); key := t.Foreign("user_id"); key.References("users") })
	},
	func() error {
		return schema.Create(c, "posts", func(t T) { t.ForeignID("user_id"); users(t.Foreign("user_id")) })
	},
	func() error { return schema.Create(c, "posts", func(t T) { t.ID(); own{t}.Foreign("user_id") }) },
}

func users(key *db.ForeignKey) { key.References("users") }
