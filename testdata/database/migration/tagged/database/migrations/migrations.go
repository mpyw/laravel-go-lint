// Package migrations has a file that only another build holds. That build runs
// the function that nothing uses in this one.
package migrations

import (
	"context"

	"go.laravel.com/db"
)

var All = []db.Migration{
	{Name: "2026_11_10_120000_create_users_table", Run: func(context.Context) error { return nil }},
}
