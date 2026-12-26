// Package migrations holds the tables.
package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// All lists the migrations.
var All = []db.Migration{{Name: "2026_01_01_000000_create_users_table", Run: createUsersTable}}

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.BigInteger("user_id").Primary()
		table.String("handle").Unique()
		table.String("password")
		table.String("remember_token")
	})
}
