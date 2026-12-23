// Package indexed gives an entry of its list an index. The gap before it holds
// entries without a name, which the framework refuses, and the analyzer is
// silent on the whole list.
package indexed

import (
	"context"

	"go.laravel.com/db"
)

func run(context.Context) error { return nil }

var All = []db.Migration{
	2: {Name: "2026_11_10_120000_create_users_table", Run: run},
	{Name: "2026_11_10_130000_create_posts_table"},
}
