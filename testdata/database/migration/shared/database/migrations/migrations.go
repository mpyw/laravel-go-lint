// Package migrations has a list with an entry that a variable holds. It has the
// name of the file whose function nothing uses, so the framework doesn't warn
// of it.
package migrations

import (
	"context"

	"go.laravel.com/db"
)

var posts = db.Migration{
	Name: "2026_11_10_130000_create_posts_table",
	Run:  func(context.Context) error { return nil },
}

var All = []db.Migration{posts}
