// Package aliased builds an index online only where the database can, which it asks through
// other names of the framework's types.
package aliased

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

type (
	DB      = db.DB
	Context = context.Context
)

func isMySQL(conn *DB) bool { return conn.Dialect() == db.MySQL }

func onMySQL(ctx Context) bool { return db.From(ctx).Dialect() == db.MySQL }

// All are the migrations.
var All = []db.Migration{
	{Name: "2026_01_01_000000_by_connection", Run: func(ctx context.Context) error {
		var conn *DB = db.From(ctx)
		if isMySQL(conn) {
			return schema.Alter(ctx, "posts", func(t *schema.Blueprint) { t.Index("slug").Online() })
		}

		return nil
	}},
	{Name: "2026_01_01_000001_by_context", Run: func(ctx Context) error {
		if onMySQL(ctx) {
			return schema.Alter(ctx, "posts", func(t *schema.Blueprint) { t.Index("title").Online() })
		}

		return nil
	}},
}
