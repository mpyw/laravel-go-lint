// Package migrations completes its list when the program starts. The framework
// takes the list as it is then, and refuses nothing.
package migrations

import (
	"context"

	"go.laravel.com/db"
)

func run(context.Context) error { return nil }

var All = []db.Migration{
	{Name: "2026_11_10_120000_create_users_table"},
}

func init() {
	for i := range All {
		All[i].Run = run
	}
	All = append(All, db.Migration{Name: "2026_11_10_130000_create_posts_table", Run: run})
}
