// Package migrations holds an application's migrations. Two of its files
// aren't in All, and nothing else of the program uses them. The oracle runs
// migrate:status on it.
package migrations

import (
	"context"

	"go.laravel.com/db"
)

var All = []db.Migration{
	{Name: "2026_11_10_120000_create_users_table", Run: createUsersTable},
	// Its file has this name, but not its function.
	{Name: "2026_11_10_130000_create_posts_table", Run: func(context.Context) error { return nil }},
	// These run the functions of files with other names.
	{Name: "create_teams_table", Run: createTeamsTable},
	{Name: "create_roles_table", Run: roles{}.up},
}

var registered []func(context.Context) error

func register(run func(context.Context) error) { registered = append(registered, run) }
