package seeded

import "go.laravel.com"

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
	Without = []laravel.Seeder{{Name: "users"}, {Name: "users", Run: teams}, {Run: users}, {Run: teams}}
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

// A form has a field of the same name.
type form struct{ Seeders []string }

var _ = form{Seeders: []string{"users", "users"}}

var _ = map[string][]laravel.Seeder{"Seeders": {{Name: "users", Run: users}, {Name: "users", Run: teams}}}
