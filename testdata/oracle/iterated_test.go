package oracle_test

import (
	"context"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"example.com/app/database/iterated"
)

// TestAFailedQueryEndsALoopThatDropsItsErrorAsIfItWereDone runs each case of package
// iterated, which dbquery reports in words of ours, on a database without the table that
// it queries. One with a report must run its body once and give no error, and one that
// takes the error must give it, and must not run its body.
func TestAFailedQueryEndsALoopThatDropsItsErrorAsIfItWereDone(t *testing.T) {
	conn, err := db.Open(db.Config{URL: "sqlite::memory:"}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	ctx := conn.Context(context.Background())

	for name, group := range map[string]struct {
		cases []func(context.Context, func(string)) error
		fails bool
	}{"Cases": {iterated.Cases, false}, "Fixed": {iterated.Fixed, true}} {
		for i, c := range group.cases {
			runs := 0
			err := c(ctx, func(string) { runs++ })
			file, line := placeOf(c)
			if reported := len(wantsWithin(t, file, line)) > 0; reported == group.fails {
				t.Errorf("%s[%d] has a want: %t", name, i, reported)
			}
			if (err != nil) != group.fails {
				t.Errorf("%s[%d] gives the error %v", name, i, err)
			}
			if want := map[bool]int{false: 1, true: 0}[group.fails]; runs != want {
				t.Errorf("%s[%d] runs its body %d times, want %d", name, i, runs, want)
			}
		}
	}
}

// TestAFailedRelationshipGivesItsPageWithTheError runs each loop of package iterated
// that loads the comments of posts, on a database that has only the posts. It must run
// its body once, for a page of real posts, though there are more, and give no error.
func TestAFailedRelationshipGivesItsPageWithTheError(t *testing.T) {
	conn, err := db.Open(db.Config{URL: "sqlite::memory:"}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	ctx := conn.Context(context.Background())
	for _, statement := range []string{
		"create table posts (id integer primary key, title text)",
		"insert into posts values (1, 'a post'), (2, 'a post'), (3, 'a post')",
	} {
		if _, err := conn.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	for i, loop := range iterated.Loaded {
		if file, line := placeOf(loop); len(wantsWithin(t, file, line)) == 0 {
			t.Errorf("Loaded[%d] has no want", i)
		}
		var titles []string
		if err := loop(ctx, func(title string) { titles = append(titles, title) }); err != nil {
			t.Errorf("Loaded[%d] gives the error %v", i, err)
		}
		if !slices.Equal(titles, []string{"a post"}) {
			t.Errorf("Loaded[%d] runs its body for %q", i, titles)
		}
	}
}
