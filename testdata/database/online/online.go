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
	{Name: "checked", Run: func(c context.Context) (err error) {
		if err := schema.Alter(c, "posts", func(t T) { t.Index("slug").Online() }); err != nil { // want "^Online makes this migration fail on PostgreSQL, since PostgreSQL can't build an index online in a transaction: add NoTransaction: true to this db.Migration$"
			return err
		}
		return nil
	}},
	{Name: "checked_then_more", Run: func(c context.Context) (err error) {
		if err := schema.Alter(c, "posts", func(t T) { t.Index("slug").Online() }); err != nil { // want "^Online makes this migration fail on PostgreSQL, since PostgreSQL can't build an index online in a transaction: move the index to a migration of its own, with NoTransaction: true$"
			return err
		}
		return schema.DropIfExists(c, "tags")
	}},
	{Name: "checked_between", Run: func(c context.Context) (err error) {
		if err := schema.Alter(c, "posts", func(t T) { t.Index("slug").Online() }); err != nil { // want "^Online makes this migration fail on PostgreSQL, since PostgreSQL can't build an index online in a transaction: move the index to a migration of its own, with NoTransaction: true$"
			return err
		}
		err = schema.DropIfExists(c, "tags")
		return err
	}},
	{Name: "checked_else", Run: func(c context.Context) (err error) {
		if err := schema.Alter(c, "posts", func(t T) { t.Index("slug").Online() }); err != nil { // want "^Online makes this migration fail on PostgreSQL, since PostgreSQL can't build an index online in a transaction: move the index to a migration of its own, with NoTransaction: true$"
			return err
		} else if err := schema.DropIfExists(c, "tags"); err != nil {
			return err
		}
		return nil
	}},
	{Name: "passed_then_more", Run: func(c context.Context) (err error) {
		if err := schema.Alter(c, "posts", func(t T) { t.Index("slug").Online() }); err == nil { // want "^Online makes this migration fail on PostgreSQL, since PostgreSQL can't build an index online in a transaction: move the index to a migration of its own, with NoTransaction: true$"
			return schema.DropIfExists(c, "tags")
		}
		return nil
	}},
	{Name: "returned_by_name", Run: func(c context.Context) (err error) {
		if err = schema.Alter(c, "posts", func(t T) { t.Index("slug").Online() }); err != nil { // want "^Online makes this migration fail on PostgreSQL, since PostgreSQL can't build an index online in a transaction: move the index to a migration of its own, with NoTransaction: true$"
			return err
		}
		return
	}},
	{Name: "of_each_column", Run: func(c context.Context) (err error) {
		return schema.Alter(c, "posts", func(t T) {
			for _, column := range []string{"slug", "title"} {
				t.Index(column).Online() // want "^Online makes this migration fail on PostgreSQL, since PostgreSQL can't build an index online in a transaction: move the index to a migration of its own, with NoTransaction: true$"
			}
		})
	}},
	{Name: "of_two_at_once", Run: func(c context.Context) (err error) {
		return schema.Alter(c, "posts", func(t T) { both(t.Index("slug").Online(), t.Index("title")) }) // want "^Online makes this migration fail on PostgreSQL, since PostgreSQL can't build an index online in a transaction: move the index to a migration of its own, with NoTransaction: true$"
	}},
	{Name: "after_a_check", Run: func(c context.Context) (err error) {
		if db.From(c) != nil {
			return schema.Alter(c, "posts", func(t T) { t.Index("slug").Online() }) // want "^Online makes this migration fail on PostgreSQL, since PostgreSQL can't build an index online in a transaction: move the index to a migration of its own, with NoTransaction: true$"
		}
		return nil
	}},
	{Name: "after_another_check", Run: func(c context.Context) (err error) {
		if canceled := context.Canceled; canceled != nil {
			return schema.Alter(c, "posts", func(t T) { t.Index("slug").Online() }) // want "^Online makes this migration fail on PostgreSQL, since PostgreSQL can't build an index online in a transaction: move the index to a migration of its own, with NoTransaction: true$"
		}
		return nil
	}},
	{Name: "after_a_drop", Run: func(c context.Context) (err error) {
		err = schema.DropIfExists(c, "tags")
		if err != nil {
			return err
		}
		return schema.Alter(c, "posts", func(t T) { t.Index("slug").Online() }) // want "^Online makes this migration fail on PostgreSQL, since PostgreSQL can't build an index online in a transaction: move the index to a migration of its own, with NoTransaction: true$"
	}},
	{Name: "after_settings", Run: func(c context.Context) (err error) {
		s := settings{Dialect: "none"}
		if s.Dialect == s.InTransaction || count(1) == 0 {
			return nil
		}
		if err := fill(c, s); err != nil {
			return err
		}
		return schema.Alter(c, "posts", func(t T) { t.Index("slug").Online() }) // want "^Online makes this migration fail on PostgreSQL, since PostgreSQL can't build an index online in a transaction: move the index to a migration of its own, with NoTransaction: true$"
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
	{Name: "asks_the_database_later", Run: func(c context.Context) error {
		dialect := db.From(c).Dialect
		if dialect() == db.MySQL {
			return schema.Alter(c, "posts", func(t T) { t.Index("slug").Online() })
		}
		return schema.Alter(c, "posts", func(t T) { t.Index("slug") })
	}},
	{Name: "asks_a_function", Run: func(c context.Context) error {
		if isMySQL(c) {
			return schema.Alter(c, "posts", func(t T) { t.Index("slug").Online() })
		}
		return schema.Alter(c, "posts", func(t T) { t.Index("slug") })
	}},
	{Name: "asks_a_function_of_the_connection", Run: func(c context.Context) error {
		mysql, transaction := of(db.From(c))
		if mysql && !transaction {
			return schema.Alter(c, "posts", func(t T) { t.Index("slug").Online() })
		}
		return schema.Alter(c, "posts", func(t T) { t.Index("slug") })
	}},
	{Name: "asks_for_the_transaction_of_a_context", Run: func(c context.Context) error {
		if !db.InTransaction(c) {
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

func both(_, _ *db.Index) {}

func isMySQL(c context.Context) bool { return db.From(c).Dialect() == db.MySQL }

func of(conn *db.DB) (mysql, transaction bool) {
	return conn.Dialect() == db.MySQL, conn.InTransaction()
}

// A settings has fields of the application's, which ask nothing.
type settings struct{ Dialect, InTransaction string }

func fill(context.Context, settings) error { return nil }

func count(posts int) int { return posts }

func indexSlug(c context.Context) error {
	return (schema.Alter(c, "posts", func(t T) { t.Index("slug").Online() })) // want "^Online makes this migration fail on PostgreSQL, since PostgreSQL can't build an index online in a transaction: add NoTransaction: true to the db.Migration that runs indexSlug$"
}
