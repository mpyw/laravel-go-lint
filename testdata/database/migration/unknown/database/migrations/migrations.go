// Package migrations has a list with names that the analyzer can't read. One
// of them is the name of the file whose function nothing uses, so the
// framework doesn't warn of it. It refuses some of the entries, and the
// analyzer is silent, since the words need the name.
package migrations

import (
	"context"

	"go.laravel.com/db"
)

func run(context.Context) error { return nil }

var name = "2026_11_10_120000_create_users_table"

var All = []db.Migration{
	{Name: name, Run: run},
	{Name: name, Run: run},
	{Name: name},
	{Name: "2026_11_10_140000_create_tags_table", Run: (func(context.Context) error)(nil)},
}
