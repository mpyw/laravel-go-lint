package oracle_test

import (
	"context"
	"strings"

	"example.com/app/database/blueprint"
	"example.com/app/database/defaults"
	"example.com/app/database/destination"
	"example.com/app/database/embedding"
	"example.com/app/database/list"
	"example.com/app/database/operator"
	"example.com/app/database/rows"
	"example.com/app/database/upserted"
	"example.com/app/database/write"
)

// databaseArea is the cases of go.laravel.com/db's query builder. The
// builder keeps its first error, which the method that runs the query
// returns. Each case gives a query, and the oracle asks for its SQL, which
// returns the error in the same way and runs no statement. A case of a
// destination runs its query on a table of its own. A case of a write does too,
// since only a write checks its query's clauses.
// A case of a default creates a table with its column, and one of a blueprint
// creates or alters a table.
// The cases of packages bound and cursor aren't here: cursor_test.go runs them. Nor are
// those of aliasedlock, which production_test.go runs.
// The Unsure of each package, its later or Later, embedding's generic, list's generic
// and unbound, destination's generic, and defaults's Later and
// generic, aren't here (see their comments).
var databaseArea = func() area {
	ctx := context.Background()
	var built operator.Built
	a := area{
		groups:  map[string][]func(){},
		origins: map[string][]any{},
		use: func(c context.Context) {
			ctx = c
			blueprint.Use(c)
			defaults.Use(c)
			list.Use(c)
			destination.Use(c)
			write.Use(c)
			upserted.Use(c)
		},
		outcome: func(run func()) (string, bool) {
			var err error
			got := panicOf(func() {
				run()
				_, _, err = built.ToSQL(ctx)
			})
			if err != nil {
				got = err.Error()
			}
			got = strings.TrimPrefix(got, "db: ")

			return got, strings.Contains(got, " isn't an operator: ") || strings.Contains(got, "In needs a slice") ||
				strings.Contains(got, " expects a string, db.Vector, ") ||
				strings.Contains(got, " needs a pointer") || strings.Contains(got, " needs a non-nil pointer") ||
				strings.HasPrefix(got, "an update or delete can't have ") || strings.HasPrefix(got, "the query reads the subquery ") ||
				strings.HasPrefix(got, "an upsert needs ") ||
				strings.HasPrefix(got, "the default of `") ||
				strings.HasPrefix(got, "Rows needs ") || strings.Contains(got, ", which has no field for the column ") ||
				strings.HasPrefix(got, "the enum column `") || strings.HasPrefix(got, "Fixed is for Binary columns, ") ||
				strings.Contains(got, "` can't change in Create, ") || strings.HasPrefix(got, "an index on `") ||
				strings.HasSuffix(got, "` references no table: call References or Constrained")
		},
	}
	for name, cases := range map[string][]func() operator.Built{
		"database/operator.Queries":    operator.Queries,
		"database/operator.Builders":   operator.Builders,
		"database/operator.Panics":     operator.Panics,
		"database/list.Queries":        list.Queries,
		"database/list.Builders":       list.Builders,
		"database/list.Ins":            list.Ins,
		"database/list.Panics":         list.Panics,
		"database/embedding.Queries":   embedding.Queries,
		"database/embedding.Builders":  embedding.Builders,
		"database/embedding.Panics":    embedding.Panics,
		"database/destination.Queries": destination.Queries,
		"database/destination.Conns":   destination.Conns,
		"database/destination.Sets":    destination.Sets,
		"database/write.Clauses":       write.Clauses,
		"database/write.Kept":          write.Kept,
		"database/write.Values":        write.Values,
		"database/write.Subqueries":    write.Subqueries,
		"database/write.Calls":         write.Calls,
		"database/write.Models":        write.Models,
		"database/rows.Inserts":        rows.Inserts,
		"database/upserted.Upserts":    upserted.Upserts,
	} {
		for _, c := range cases {
			a.groups[name] = append(a.groups[name], func() { built = c() })
			a.origins[name] = append(a.origins[name], c)
		}
	}
	for name, cases := range map[string][]func(defaults.T) defaults.C{
		"database/defaults.Columns": defaults.Columns,
		"database/defaults.Raws":    defaults.Raws,
	} {
		for _, c := range cases {
			a.groups[name] = append(a.groups[name], func() { built = defaults.Created(c) })
			a.origins[name] = append(a.origins[name], c)
		}
	}
	for name, cases := range map[string][]func() error{
		"database/blueprint.Columns": blueprint.Columns,
		"database/blueprint.Tables":  blueprint.Tables,
		"database/blueprint.Changes": blueprint.Changes,
		"database/blueprint.Keys":    blueprint.Keys,
	} {
		for _, c := range cases {
			a.groups[name] = append(a.groups[name], func() { built = blueprint.Ran(c) })
			a.origins[name] = append(a.origins[name], c)
		}
	}
	for _, c := range blueprint.Helpers {
		name := "database/blueprint.Helpers"
		a.groups[name] = append(a.groups[name], func() { built = blueprint.Created(c) })
		a.origins[name] = append(a.origins[name], c)
	}

	return a
}()
