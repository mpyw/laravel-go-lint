// Package migrations builds its list with calls, so the analyzer reads none of
// it. The framework refuses the entry without a function.
package migrations

import (
	"slices"

	"go.laravel.com/db"
)

var All = slices.Concat([]db.Migration{{Name: "2026_11_10_120000_create_users_table"}}, more)

var more []db.Migration
