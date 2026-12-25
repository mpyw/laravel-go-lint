package seeded

import (
	"context"

	"go.laravel.com"
)

var (
	key   = "users"
	other = laravel.Seeder{Name: "users", Run: users}
)

// Unsure are lists that the analyzer leaves alone.
var Unsure = [][]laravel.Seeder{
	{{Name: "users", Run: users}, {Name: "users", Run: teams}},
}

// These have a name that isn't known, an entry that isn't written out, one without
// keys, one without a function, and one with an index.
var (
	Unknown = []laravel.Seeder{{Name: key, Run: users}, {Name: key, Run: teams}}
	Kept    = []laravel.Seeder{other, {Name: "users", Run: teams}}
	Unkeyed = []laravel.Seeder{{"users", false, users}, {"users", false, teams}}
	Without = []laravel.Seeder{{Name: "users"}, {Name: "users", Run: teams}, {Name: "teams", Run: teams}, {Name: "teams"}, {Run: users}, {Run: teams}}
	Indexed = []laravel.Seeder{1: {Name: "users", Run: users}, 0: {Name: "users", Run: teams}}
	Joined  = append(Kept, laravel.Seeder{Name: "users", Run: teams})
)

// chosen is a list that the package chooses from.
var chosen = []laravel.Seeder{{Name: "users", Run: users}, {Name: "users", Run: teams}}

// Choose gives one of the two.
func Choose(big bool) laravel.Seeder {
	if big {
		return chosen[1]
	}
	return chosen[0]
}

// A registry isn't the framework's.
type registry struct{}

func (registry) Seeders(...laravel.Seeder) {}

func (registry) Migrations(...laravel.Seeder) {}

func register(r registry, app *laravel.Registrar) {
	r.Seeders(laravel.Seeder{Name: "users", Run: users}, laravel.Seeder{Name: "users", Run: teams})
	app.Seeders()
	app.Seeders(Kept...)
}

// A form has a field of the same name.
type form struct {
	Seeders []struct {
		Name string
		Run  func(context.Context) error
	}
}

var _ = form{Seeders: []struct {
	Name string
	Run  func(context.Context) error
}{{Name: "users", Run: users}, {Name: "users", Run: teams}}}

var _ = map[string][]laravel.Seeder{"Seeders": {{Name: "users", Run: users}, {Name: "users", Run: teams}}}
