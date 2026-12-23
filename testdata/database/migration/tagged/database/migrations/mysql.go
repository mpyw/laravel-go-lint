//go:build mysql

package migrations

import "go.laravel.com/db"

func init() {
	All = append(All, db.Migration{Name: "2026_11_10_130000_create_posts_table", Run: createPostsTable})
}
