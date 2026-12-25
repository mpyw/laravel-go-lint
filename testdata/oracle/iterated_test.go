package oracle_test

import (
	"context"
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
