package bound

import (
	"context"
	"database/sql/driver"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type (
	// An optional gives its value only through a pointer.
	optional struct{ n int64 }
	// A half has a Value method that isn't a driver.Valuer's.
	half struct{ n int64 }
)

func (o *optional) Value() (driver.Value, error) { return o.n, nil }

func (h half) Value() (int64, error) { return h.n, nil }

var (
	name    = "a"
	cutoff  = time.Time{}
	pointer = &id
)

const byName = "select * from bound_tags where name = ?"

// Surplus are queries with more values than placeholders. The oracle runs each on
// SQLite: one with a want must run all the same, and one without must run too.
var Surplus = []func(ctx context.Context) error{
	// Each function that takes SQL and its values.
	func(ctx context.Context) error { return only(db.Select[Tag](ctx, byName, name, id)) },           // want `^this query fails, or misses id on SQLite, since this SQL has 1 \? outside quotes for 2 values: write a \? for id, or remove id$`
	func(ctx context.Context) error { return only(db.SelectOne[Tag](ctx, byName, name, id)) },        // want `^this query fails, or misses id on SQLite, since this SQL has 1 \? outside quotes for 2 values: write a \? for id, or remove id`
	func(ctx context.Context) error { return db.SelectInto(ctx, &[]Tag{}, byName, name, id) },        // want `^this query fails, or misses id on SQLite, since this SQL has 1 \? outside quotes for 2 values: write a \? for id, or remove id`
	func(ctx context.Context) error { return db.SelectOneInto(ctx, &Tag{}, byName, name, id) },       // want `^this query fails, or misses id on SQLite, since this SQL has 1 \? outside quotes for 2 values: write a \? for id, or remove id`
	func(ctx context.Context) error { return db.SelectSets(ctx, []any{&[]Tag{}}, byName, name, id) }, // want `^this query fails, or misses id on SQLite, since this SQL has 1 \? outside quotes for 2 values: write a \? for id, or remove id`
	func(ctx context.Context) error {
		return only(db.Exec(ctx, "delete from bound_tags where name = ?", name, id)) // want `^this query fails, or misses id on SQLite, since this SQL has 1 \? outside quotes for 2 values: write a \? for id, or remove id`
	},
	func(ctx context.Context) error {
		for _, err := range db.Cursor[Tag](ctx, byName, name, id) { // want `^this query fails, or misses id on SQLite, since this SQL has 1 \? outside quotes for 2 values: write a \? for id, or remove id`
			return err
		}
		return nil
	},
	func(ctx context.Context) error { return only(db.From(ctx).Select[Tag](ctx, byName, name, id)) },   // want `^this query fails, or misses id on SQLite, since this SQL has 1 \? outside quotes for 2 values: write a \? for id, or remove id`
	func(ctx context.Context) error { return only(tags().WhereRaw("name = ?", name, id).Exists(ctx)) }, // want `^this query fails, or misses id on SQLite, since this SQL has 1 \? outside quotes for 2 values: write a \? for id, or remove id`
	func(ctx context.Context) error {
		return only(tags().Where("id", "=", 9).OrWhereRaw("name = ?", name, id).Exists(ctx)) // want `^this query fails, or misses id on SQLite, since this SQL has 1 \? outside quotes for 2 values: write a \? for id, or remove id`
	},
	func(ctx context.Context) error {
		return only(tags().SelectRaw("id + ?", id, 2).Get[int](ctx)) // want `^this query fails, or misses 2 on SQLite, since this SQL has 1 \? outside quotes for 2 values: write a \? for 2, or remove 2$`
	},
	func(ctx context.Context) error {
		return only(tags().OrderByRaw("id desc", id).Get[Tag](ctx)) // want `^this query fails, or misses id on SQLite, since this SQL has 0 \? outside quotes for 1 values: write a \? for id, or remove id`
	},
	func(ctx context.Context) error {
		return only(tags().GroupBy("id").HavingRaw("id > ?", 0, id).Pluck[int](ctx, "id")) // want `^this query fails, or misses id on SQLite, since this SQL has 1 \? outside quotes for 2 values: write a \? for id, or remove id`
	},
	func(ctx context.Context) error {
		return only(model.Query[Tag]().WhereRaw("name = ?", name, id).Get(ctx)) // want `^this query fails, or misses id on SQLite, since this SQL has 1 \? outside quotes for 2 values: write a \? for id, or remove id`
	},
	func(ctx context.Context) error {
		return only(tags().Update(ctx, db.Values{"name": db.Raw("name || ?", name, id)})) // want `^this query fails, or misses id on SQLite, since this SQL has 1 \? outside quotes for 2 values: write a \? for id, or remove id`
	},
	// The value of each kind that a driver takes.
	func(ctx context.Context) error {
		return only(tags().WhereRaw("name = ?", name, "b").Exists(ctx)) // want `^this query fails, or misses "b" on SQLite, since this SQL has 1 \? outside quotes for 2 values: write a \? for "b", or remove "b"`
	},
	func(ctx context.Context) error {
		return only(tags().WhereRaw("name = ?", name, 1.5).Exists(ctx)) // want `^this query fails, or misses 1\.5 on SQLite, since this SQL has 1 \? outside quotes for 2 values: write a \? for 1\.5, or remove 1\.5`
	},
	func(ctx context.Context) error {
		return only(tags().WhereRaw("name = ?", name, true).Exists(ctx)) // want `^this query fails, or misses true on SQLite, since this SQL has 1 \? outside quotes for 2 values: write a \? for true, or remove true`
	},
	func(ctx context.Context) error {
		return only(tags().WhereRaw("name = ?", name, []byte("b")).Exists(ctx)) // want `^this query fails, or misses \[\]byte\("b"\) on SQLite, since this SQL has 1 \? outside quotes for 2 values: write a \? for \[\]byte\("b"\), or remove \[\]byte\("b"\)`
	},
	func(ctx context.Context) error {
		return only(tags().WhereRaw("name = ?", name, cutoff).Exists(ctx)) // want `^this query fails, or misses cutoff on SQLite, since this SQL has 1 \? outside quotes for 2 values: write a \? for cutoff, or remove cutoff`
	},
	func(ctx context.Context) error {
		return only(tags().WhereRaw("name = ?", name, code{1}).Exists(ctx)) // want `^this query fails, or misses code\{…\} on SQLite, since this SQL has 1 \? outside quotes for 2 values: write a \? for code\{…\}, or remove code\{…\}`
	},
	// The quotes take the placeholder.
	func(ctx context.Context) error {
		return only(tags().WhereRaw("name like '%?%'", name).Exists(ctx)) // want `^this query fails, or misses name on SQLite, since this SQL has 0 \? outside quotes for 1 values: write a \? for name, or remove name`
	},

	// The values are as many as the placeholders.
	func(ctx context.Context) error { return only(db.Select[Tag](ctx, byName, name)) },
	func(ctx context.Context) error {
		return only(tags().WhereRaw("name = ? or id = ?", name, id).Exists(ctx))
	},
	func(ctx context.Context) error { return only(tags().WhereRaw("name = 'a?'").Exists(ctx)) },
	// A value whose method pgx doesn't find.
	func(ctx context.Context) error {
		return only(tags().WhereRaw("name = ?", name, byPointer(1)).Exists(ctx)) // want `^this query fails, or misses byPointer\(1\) on SQLite, since this SQL has 1 \? outside quotes for 2 values: write a \? for byPointer\(1\), or remove byPointer\(1\)`
	},
}

// UnsureSurplus are queries with more values than placeholders that the analyzer
// leaves alone. The oracle doesn't run them.
var UnsureSurplus = []func(ctx context.Context) error{
	// A database may count other placeholders.
	func(ctx context.Context) error { return only(tags().WhereRaw("id = ? -- and", id, id).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw("id = ? /* and */", id, id).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw("id = ? # why", id, id).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw("name ?? 'a'", name).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw("id = ?1", id, id).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw("id = :id", id).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw("id = @id", id).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw("id = $1", id).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw("[id] = 1", id).Exists(ctx)) },
	func(ctx context.Context) error {
		return only(tags().WhereRaw(`name = '\'' and id = ?`, name, id).Exists(ctx))
	},
	// Even in quotes, since a comment there may not be one.
	func(ctx context.Context) error {
		return only(tags().WhereRaw(`name = ? and name <> '-- :a'`, name, id).Exists(ctx))
	},
	// A value may hold placeholders, or be refused.
	func(ctx context.Context) error { return only(tags().WhereRaw("id = 1", db.Raw("?", id)).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw("id = 1", anything).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw("id = 1", ids).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw("id = 1", pointer).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw("id = 1", nil).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw("id = 1", optional{1}).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw("id = 1", half{1}).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw("id = 1", Tag{}).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw("id = 1", complex(1, 1)).Exists(ctx)) },
	// The SQL or the values aren't known.
	func(ctx context.Context) error { return only(tags().WhereRaw(where, id, id).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw("id = 1", values...).Exists(ctx)) },
}

// Methods of pgx's QueryRewriter, on types that a driver would take for values.
type (
	rewriter int
	renamed  = rewriter
	// A pointer has this method, and pgx doesn't find it on a value.
	byPointer int
)

func (rewriter) RewriteQuery() {}

func (*byPointer) RewriteQuery() {}

// Options are queries with a value that pgx takes for an option, so PostgreSQL
// runs them. The oracle doesn't run them.
var Options = []func(ctx context.Context) error{
	func(ctx context.Context) error { return only(db.Select[Tag](ctx, byName, rewriter(1), name)) },
	func(ctx context.Context) error {
		return only(tags().WhereRaw("name = ?", name, renamed(1)).Exists(ctx))
	},
}

// ofType has a value of a type that isn't known, which may be a db.Expr.
func ofType[T any](ctx context.Context, v T) error {
	return only(tags().WhereRaw("id = 1", v).Exists(ctx))
}
