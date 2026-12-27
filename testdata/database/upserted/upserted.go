// Package upserted holds the upserts without a unique column, which dbquery reports. The
// oracle runs each case of Upserts.
package upserted

import (
	"context"

	"go.laravel.com/db"

	"example.com/app/database/operator"
)

// A Built is a query whose SQL the oracle asks for. A case here has run its upsert
// already, and gives the error of that.
type Built = operator.Built

type done struct{ err error }

func (d done) ToSQL(context.Context) (string, []any, error) { return "", nil, d.err }

func ran(_ int64, err error) Built { return done{err} }

// Use gives the cases the context to write with, and makes the table that they write to.
func Use(c context.Context) {
	ctx = c
	if _, err := db.From(c).Exec(ctx, "create table upserted_users (email text primary key, name text)"); err != nil {
		panic(err)
	}
}

type (
	names  []string
	listed = []string
	// people embeds the query, whose methods it has.
	people struct{ *db.Query }
	// A shelf has a method of the query's name.
	shelf struct{}
)

func (shelf) Upsert(context.Context, []db.Values, []string, []string) (int64, error) { return 0, nil }

var (
	ctx   = context.Background()
	rows  = []db.Values{{"email": "a@example.com", "name": "A"}}
	key   = []string{"email"}
	unset []string
)

func table() *db.Query { return db.Table("upserted_users") }

func given() (context.Context, []db.Values, []string, []string) { return ctx, rows, nil, nil }

// Upserts are the cases.
var Upserts = []func() Built{
	func() Built {
		return ran(db.Table("upserted_users").Upsert(ctx, rows, nil, []string{"name"})) // want `an upsert needs at least one unique column$`
	},
	func() Built {
		return ran(db.Table("upserted_users").Upsert(ctx, rows, []string{}, nil)) // want `an upsert needs at least one unique column$`
	},
	func() Built {
		return ran(db.Table("upserted_users").UpsertSet(ctx, []db.Values{{"email": "b@example.com"}}, nil, db.Values{"name": "B"})) // want `an upsert needs at least one unique column$`
	},
	func() Built {
		return ran(table().Upsert(ctx, rows, (names{}), nil)) // want `an upsert needs at least one unique column$`
	},
	func() Built {
		return ran(table().Upsert(ctx, rows, listed(nil), nil)) // want `an upsert needs at least one unique column$`
	},
	func() Built {
		return ran((*db.Query).Upsert(table(), ctx, rows, []string{}, nil)) // want `an upsert needs at least one unique column$`
	},
	func() Built {
		return ran(people{table()}.UpsertSet(ctx, rows, nil, nil)) // want `an upsert needs at least one unique column$`
	},

	// The unique columns are there.
	func() Built { return ran(table().Upsert(ctx, rows, []string{"email"}, []string{"name"})) },
	func() Built { return ran(table().UpsertSet(ctx, rows, []string{"email"}, db.Values{"name": "B"})) },
	func() Built { return ran(table().Upsert(ctx, rows, key, nil)) },
	// An upsert of no rows writes nothing, and fails for nothing.
	func() Built { return ran(table().Upsert(ctx, nil, nil, nil)) },
	func() Built { return ran(table().Upsert(ctx, []db.Values{}, nil, nil)) },
	func() Built { return ran(table().UpsertSet(ctx, []db.Values(nil), []string{}, nil)) },
	func() Built { return ran(shelf{}.Upsert(ctx, rows, nil, nil)) },
}

// Unsure are upserts whose columns aren't written in the call. The oracle doesn't run
// them.
func Unsure() {
	_, _ = table().Upsert(ctx, rows, unset, nil)
	_, _ = table().Upsert(ctx, rows, make([]string, 0), nil)
	_, _ = table().Upsert(given())
}
