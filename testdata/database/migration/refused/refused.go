// Package refused lists migrations that go.laravel.com/db refuses to run. Its
// error stops every migration of the list. The oracle gives the framework the
// entries one by one, and leaves each refused one out of the next list.
package refused

import (
	"context"

	"go.laravel.com/db"
)

const (
	posts = "2026_11_10_130000_create_posts_table"
	empty = ""
)

func run(context.Context) error { return nil }

type step struct{}

func (step) run(context.Context) error { return nil }

var (
	later  = run
	name   = "2026_11_10_110000_create_plans_table"
	shared = db.Migration{Name: "2026_11_10_115000_create_words_table", Run: run}
)

// Drafts isn't called All, so nothing says that the application runs it.
var Drafts = []db.Migration{{Name: "2026_11_12_120000_create_drafts_table"}}

var All = []db.Migration{
	// The analyzer can't read these two names, and reads on.
	{Name: name, Run: run},
	shared,
	{Name: "2026_11_10_120000_create_users_table", Run: run},
	{Name: posts, Run: step{}.run},
	{Name: "2026_11_10_140000_create_tags_table", Run: later, NoTransaction: true},
	{"2026_11_10_150000_create_teams_table", run, false},
	db.Migration{Name: "2026_11_10_160000_create_roles_table", Run: func(context.Context) error { return nil }},

	{},                      // want "a migration has no name"
	{Run: run},              // want "a migration has no name"
	{Name: empty, Run: run}, // want "a migration has no name"
	{"", nil, false},        // want "a migration has no name"

	{Name: "2026_11_10_170000_create_votes_table"},                                  // want "the migration `2026_11_10_170000_create_votes_table` has no Run function"
	{Name: "2026_11_10_180000_create_likes_table", Run: nil},                        // want "the migration `2026_11_10_180000_create_likes_table` has no Run function"
	{"2026_11_10_190000_create_links_table", nil, true},                             // want "the migration `2026_11_10_190000_create_links_table` has no Run function"
	db.Migration{Name: "2026_11_10_200000_create_pages_table", NoTransaction: true}, // want "the migration `2026_11_10_200000_create_pages_table` has no Run function"
	// It takes the name of an entry that is refused already.
	{Name: "2026_11_10_170000_create_votes_table", Run: run},

	{Name: "2026_11_10_120000_create_users_table", Run: later}, // want "two migrations are named `2026_11_10_120000_create_users_table`"
	{Name: "2026_11_10_130000_create_posts_table", Run: run},   // want "two migrations are named `2026_11_10_130000_create_posts_table`"
	// Its name is taken, but it has no function either.
	{Name: "2026_11_10_120000_create_users_table"},           // want "the migration `2026_11_10_120000_create_users_table` has no Run function"
	{Run: run, Name: "2026_11_10_120000_create_users_table"}, // want "two migrations are named `2026_11_10_120000_create_users_table`"
	// Names are compared as they are.
	{Name: "2026_11_10_120000_Create_Users_Table", Run: run},
}
