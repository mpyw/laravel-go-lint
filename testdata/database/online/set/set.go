// Package set gives its migrations NoTransaction after it has written them out, so the
// analyzer is silent on them.
package set

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Migrations gives the package's migrations.
func Migrations() []db.Migration {
	list := []db.Migration{{Name: "index_posts_slug", Run: func(c context.Context) error {
		return schema.Alter(c, "posts", func(t *schema.Blueprint) { t.Index("slug").Online() })
	}}}
	for i := range list {
		list[i].NoTransaction = true
	}
	return list
}
