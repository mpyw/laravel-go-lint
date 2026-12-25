// Package placed holds the cases of a column that is given a place in a new table.
// SQLite takes each case. The oracle reads the SQL that MySQL would get.
package placed

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// T keeps a case on one line, where its want is found.
type T = *schema.Blueprint

type (
	// own has methods of its own by the blueprint's and the column's names.
	own struct{ t T }
)

func (o own) After(string) own                    { return o }
func (o own) Place(name string, add func(T)) *own { add(o.t); return &o }

func s(c context.Context) *db.SchemaBuilder { return db.From(c).Schema() }

const id = "id"

// Tables are the cases. A database has the table users when one runs, and no table
// posts.
var Tables = []func(c context.Context) error{
	func(c context.Context) error {
		return schema.Create(c, "posts", func(t T) { t.ID(); t.Text("a").After("id") }) // want "^After makes Create fail on MySQL and MariaDB, since a new table has its columns in the order of their calls: remove After, and add the column where it belongs among the others$"
	},
	func(c context.Context) error {
		return schema.Create(c, "posts", func(t T) { t.Text("a"); t.ID().First() }) // want "^First makes Create fail on MySQL and MariaDB, since a new table has its columns in the order of their calls: remove First, and add the column where it belongs among the others$"
	},
	func(c context.Context) error {
		return s(c).Create(c, "posts", func(t T) { t.ID(); t.Text("a").After(id).Nullable() }) // want "^After makes Create fail"
	},
	func(c context.Context) error {
		return schema.Create(c, "posts", func(t T) { t.ID(); t.ForeignID("user_id").After("id").Constrained() }) // want "^After makes Create fail"
	},
	func(c context.Context) error {
		return schema.Create(c, "posts", func(t T) { t.ID(); t.After("id", func(t T) { t.Text("a").Nullable() }) }) // want "^After makes Create fail on MySQL and MariaDB, since a new table has its columns in the order of their calls: move the columns out of After, to where they belong among the others$"
	},
	func(c context.Context) error {
		return schema.Create(c, "posts", func(t T) { t.ID(); t.After("id", (func(u T) { u.ForeignID("b").References("users") })) }) // want "^After makes Create fail"
	},
	func(c context.Context) error {
		return schema.Create(c, "posts", func(t T) { t.ID(); t.After("", func(t T) { t.Text("a").First() }) }) // want "^First makes Create fail"
	},

	// What the reports say to write.
	func(c context.Context) error { return schema.Create(c, "posts", func(t T) { t.ID(); t.Text("a") }) },
	func(c context.Context) error {
		return schema.Create(c, "posts", func(t T) { t.ID(); t.ForeignID("user_id").Constrained() })
	},

	func(c context.Context) error {
		return schema.Alter(c, "users", func(t T) { t.Text("a").Nullable().After("id") })
	},
	func(c context.Context) error {
		return schema.Alter(c, "users", func(t T) { t.Text("a").Nullable().First() })
	},
	func(c context.Context) error {
		return schema.Alter(c, "users", func(t T) { t.After("id", func(t T) { t.Text("a").Nullable() }) })
	},
	func(c context.Context) error { return schema.Create(c, "posts", func(t T) { t.ID().After("") }) },
	func(c context.Context) error {
		return schema.Create(c, "posts", func(t T) { t.After("", func(t T) { t.ID() }) })
	},
	func(c context.Context) error {
		return schema.Create(c, "posts", func(t T) { t.ID(); t.After("id", func(t T) { t.Index("id") }) })
	},
	func(c context.Context) error {
		return schema.Create(c, "posts", func(t T) { t.ID(); t.After("id", func(T) {}) })
	},
	func(c context.Context) error {
		return schema.Create(c, "posts", func(t T) { t.ID(); own{t}.After("id") })
	},
	// The column is of another blueprint, whose Alter adds it.
	func(c context.Context) (err error) {
		return schema.Alter(c, "users", func(p T) {
			err = schema.Create(c, "posts", func(t T) { t.ID(); p.Text("a").Nullable().After("id") })
		})
	},
}

// Unsure are calls that the analyzer leaves alone, and that MySQL refuses. The
// oracle doesn't run them.
var Unsure = []func(c context.Context, name string) error{
	func(c context.Context, name string) error {
		return schema.Create(c, "posts", func(t T) { t.ID(); t.Text("a").After(name) })
	},
	func(c context.Context, name string) error {
		return schema.Create(c, "posts", func(t T) { t.ID(); a := t.Text("a"); a.After("id") })
	},
	func(c context.Context, _ string) error {
		return schema.Create(c, "posts", func(t T) { t.ID(); t.After("id", add) })
	},
	func(c context.Context, _ string) error {
		return schema.Create(c, "posts", func(t T) { t.ID(); t.After("id", func(t T) { t.Timestamps() }) })
	},
	func(c context.Context, _ string) error {
		return schema.Create(c, "posts", func(t T) {
			t.ID()
			t.After("id", func(t T) {
				if t != nil {
					t.Text("a")
				}
			})
		})
	},
	func(c context.Context, _ string) error {
		return schema.Create(c, "posts", func(t T) { t.ID(); t.After("id", func(t T) { a := t.Text("a"); a.Nullable() }) })
	},
	func(c context.Context, _ string) error {
		return schema.Create(c, "posts", func(t T) { t.ID(); own{t}.Place("id", func(t T) { t.Text("a").After("id") }) })
	},
	func(c context.Context, _ string) error {
		return schema.Create(c, "posts", func(p T) { p.ID(); _ = schema.Alter(c, "users", func(t T) { p.Text("a").After("id") }) })
	},
	func(c context.Context, _ string) error { return schema.Create(c, "posts", define) },
	func(c context.Context, _ string) error {
		return schema.Create(c, "posts", func(t T) { t.ID(); t.After("id", func(t T) { add(t) }) })
	},
	func(c context.Context, _ string) error {
		return schema.Create(c, "posts", func(t T) { t.ID(); t.After("id", func(T) { t.Text("a") }) })
	},
	func(c context.Context, _ string) error {
		return schema.Create(c, "posts", func(t T) { t.ID(); (*db.Column).After(both(t)) })
	},
}

func add(t T) { t.Text("a") }

func both(t T) (*db.Column, string) { return t.Text("a"), "id" }

func define(t T) { t.ID(); t.Text("a").After("id") }
