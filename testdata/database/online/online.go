// Package online holds the migrations that build an index online. SQLite runs each
// of them. The oracle reads the SQL that PostgreSQL would get, and whether that is in
// a transaction.
package online

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// T keeps a case on one line, where its want is found.
type T = *schema.Blueprint

// Migrations are the cases. A database has the table posts when one runs, with the
// columns slug and title.
var Migrations = []db.Migration{
	{Name: "named", Run: (indexSlug)},
	{Name: "again", Run: (indexSlug)},
	{Name: "written_out", NoTransaction: false, Run: func(c context.Context) error {
		return schema.Alter(c, "posts", func(t T) { t.Unique("slug").Name("slugs").Online() }) // want "^Online makes this migration fail on PostgreSQL, since PostgreSQL can't build an index online in a transaction: add NoTransaction: true to this db.Migration$"
	}},
	{Name: "after_another_statement", Run: func(c context.Context) error {
		if err := schema.Alter(c, "posts", func(t T) { t.Text("body").Nullable() }); err != nil {
			return err
		}
		return schema.Alter(c, "posts", func(t T) { t.Index("body").Online() }) // want "^Online makes this migration fail on PostgreSQL, since PostgreSQL can't build an index online in a transaction: move the index to a migration of its own, with NoTransaction: true$"
	}},
	{Name: "with_another_index", Run: func(c context.Context) error {
		return schema.Alter(c, "posts", func(t T) { t.Index("slug"); (t.Index("title")).Online() }) // want "^Online makes this migration fail on PostgreSQL, since PostgreSQL can't build an index online in a transaction: move the index to a migration of its own, with NoTransaction: true$"
	}},
	{Name: "of_a_new_table", Run: func(c context.Context) error {
		return schema.Create(c, "tags", func(t T) { t.ID(); t.Text("name"); t.Index("name").Online() }) // want "^Online makes this migration fail on PostgreSQL, since PostgreSQL can't build an index online in a transaction: remove Online, which the index of a new table doesn't need$"
	}},

	// What the reports say to write.
	{Name: "outside_a_transaction", NoTransaction: true, Run: func(c context.Context) error {
		return schema.Alter(c, "posts", func(t T) { t.Index("slug").Online() })
	}},
	{Name: "of_a_new_table_fixed", Run: func(c context.Context) error {
		return schema.Create(c, "tags", func(t T) { t.ID(); t.Text("name"); t.Index("name") })
	}},

	// The framework builds no primary key online.
	{Name: "primary", Run: func(c context.Context) error {
		return schema.Create(c, "tags", func(t T) { t.Text("name"); t.Primary("name").Online() })
	}},
	{Name: "asks_the_database", Run: func(c context.Context) error {
		if db.From(c).Dialect() == db.MySQL {
			return schema.Alter(c, "posts", func(t T) { t.Index("slug").Online() })
		}
		return schema.Alter(c, "posts", func(t T) { t.Index("slug") })
	}},
	{Name: "asks_for_a_transaction", Run: func(c context.Context) error {
		if !db.From(c).InTransaction() {
			return schema.Alter(c, "posts", func(t T) { t.Index("slug").Online() })
		}
		return schema.Alter(c, "posts", func(t T) { t.Index("slug") })
	}},
	{Name: "without_an_index", Run: func(c context.Context) error { return schema.DropIfExists(c, "tags") }},
}

func indexSlug(c context.Context) error {
	return (schema.Alter(c, "posts", func(t T) { t.Index("slug").Online() })) // want "^Online makes this migration fail on PostgreSQL, since PostgreSQL can't build an index online in a transaction: add NoTransaction: true to the db.Migration that runs indexSlug$"
}
