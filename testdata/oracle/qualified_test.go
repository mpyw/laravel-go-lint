package oracle_test

import (
	"context"
	"strings"
	"testing"

	"go.laravel.com/db"

	"example.com/app/model/qualified"
)

// TestAnAggregateOrderTakesNoTable runs each case of package qualified on
// SQLite. The words of modelcolumn's reports there are ours, since each
// database has its own. A case with a report must fail for a name that has the
// framework's join in it, and one without must run.
func TestAnAggregateOrderTakesNoTable(t *testing.T) {
	ctx := writeContext(t)
	for _, statement := range []string{
		"create table qualified_users (id integer primary key)",
		"create table qualified_posts (id integer primary key, user_id integer, votes integer, options text)",
		"create table qualified_notes (id integer primary key, user_id integer, votes integer)",
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	for name, cases := range map[string][]func(context.Context) error{
		"Cases": qualified.Cases, "Clean": qualified.Clean, "Later": qualified.Later,
	} {
		for i, run := range cases {
			file, line := placeOf(run)
			if reported := len(wantsWithin(t, file, line)) > 0; reported != (name == "Cases") {
				t.Errorf("%s[%d] has a want: %t", name, i, reported)
			}
			err := run(ctx)
			switch {
			case name == "Clean" && err != nil:
				t.Errorf("Clean[%d] fails: %v", i, err)
			case name == "Cases" && (err == nil || !strings.Contains(err.Error(), "SQL logic error")):
				t.Errorf("Cases[%d] gives %v", i, err)
			case name == "Later" && (err == nil || !strings.Contains(err.Error(), "the JSON path laravel_sum_posts_")):
				t.Errorf("Later[%d] gives %v", i, err)
			}
		}
	}
}
