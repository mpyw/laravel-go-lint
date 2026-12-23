// Package migrations isn't in a directory called database/migrations, as a
// Laravel package's needn't be. The framework reads the files of that
// directory only, and says nothing of this one's.
package migrations

import (
	"context"

	"go.laravel.com/db"
)

var All = []db.Migration{
	{Name: "2026_11_10_120000_create_users_table", Run: func(context.Context) error { return nil }},
}
