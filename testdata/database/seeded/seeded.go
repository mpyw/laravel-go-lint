// Package seeded holds lists of seeders. The oracle runs db:seed with each list, and
// asks which of its seeders ran.
package seeded

import (
	"context"

	"go.laravel.com"

	"example.com/app/database/seeded/shared"
)

// Ran counts the runs of each function.
var Ran = shared.Ran

func users(context.Context) error { Ran["users"]++; return nil }

func teams(context.Context) error { Ran["teams"]++; return nil }

const name = "users"

var (
	// All is reported in its place.
	All = []laravel.Seeder{
		{Name: "users", Run: users},
		{Name: "users", Run: teams}, // want "^this seeder never runs, since an earlier one in the list has the name `users` too: give it a name of its own$"
		{Name: "teams", Run: teams},
	}
	// Twice has one function under one name.
	Twice = ([]laravel.Seeder{
		{Name: name, Run: users},
		{Name: "users", Run: (users), WithoutEvents: true}, // want "^this seeder never runs, since an earlier one in the list has the name `users` too: remove it, as the earlier one runs the same function$"
	})
	// Literals has functions without a name.
	Literals = []laravel.Seeder{
		{Name: "users", Run: func(context.Context) error { Ran["first"]++; return nil }},
		{Name: "users", Run: func(context.Context) error { Ran["second"]++; return nil }}, // want "^this seeder never runs, since an earlier one in the list has the name `users` too: give it a name of its own$"
	}
	// Methods has one method of two values.
	Methods = []laravel.Seeder{
		{Name: "rows", Run: table("a").seed},
		{Name: "rows", Run: table("b").seed}, // want "^this seeder never runs, since an earlier one in the list has the name `rows` too: give it a name of its own$"
	}
	// Options is an application's.
	Options = laravel.Options{Seeders: []laravel.Seeder{
		{Name: "users", Run: shared.Users},
		{Name: "users", Run: shared.Users}, // want "^this seeder never runs, since an earlier one in the list has the name `users` too: remove it, as the earlier one runs the same function$"
	}}

	// Fixed is what the reports say to write.
	Fixed = []laravel.Seeder{{Name: "users", Run: users}, {Name: "teams", Run: teams}}
)

// Register registers a package's seeders.
func Register(app *laravel.Registrar) {
	app.Seeders(
		laravel.Seeder{Name: "users", Run: users},
		laravel.Seeder{Name: "users", Run: teams}, // want "^this seeder never runs, since an earlier one in the list has the name `users` too: give it a name of its own$"
	)
}

// RegisterList registers those of a list.
func RegisterList(app *laravel.Registrar) {
	app.Seeders([]laravel.Seeder{
		{Name: "users", Run: users},
		{Name: "users", Run: teams}, // want "^this seeder never runs, since an earlier one in the list has the name `users` too: give it a name of its own$"
	}...)
}

type table string

func (t table) seed(context.Context) error { Ran[string(t)]++; return nil }
