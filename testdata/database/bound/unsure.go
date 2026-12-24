package bound

import (
	"context"

	"go.laravel.com/db"
)

var (
	anything any = ids
	where        = "id in (?)"
)

func condition() (string, any) { return where, ids }

func query(ctx context.Context) (context.Context, string, any) { return ctx, byID, ids }

type box[T any] struct{ V T }

// generic has methods with type parameters, which no driver finds.
type generic struct{ n int64 }

func (g generic) Value[T any]() (T, error) { return *new(T), nil }

func (g generic) MarshalText[T any]() (T, error) { return *new(T), nil }

// Unsure are queries that the analyzer leaves alone. The oracle doesn't run them,
// since SQLite's driver refuses the slice of each, or gets another number of
// values.
var Unsure = []func(ctx context.Context) error{
	// PostgreSQL takes a slice there.
	func(ctx context.Context) error { return only(tags().WhereRaw("id = any(?)", ids).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw("id = ?", ids).Exists(ctx)) },
	// Lists of more than one value, which may each be an array.
	func(ctx context.Context) error { return only(tags().WhereRaw("id in (?, ?)", ids, ids).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw("id in (0, ?)", ids).Exists(ctx)) },
	// The type, the SQL, or the values aren't known.
	func(ctx context.Context) error { return only(tags().WhereRaw("id in (?)", anything).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw("id in (?)", &ids).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw(where, ids).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw(condition()).Exists(ctx)) },
	func(ctx context.Context) error { return only(db.Exec(query(ctx))) },
	func(ctx context.Context) error {
		return only(tags().WhereRaw("id in (?)", []box[struct{ X int }]{}).Exists(ctx))
	},
	// Items that no driver binds, so that db.In doesn't help.
	func(ctx context.Context) error {
		return only(tags().WhereRaw("name in (?)", []Tag{{Name: "a"}}).Exists(ctx))
	},
	func(ctx context.Context) error {
		return only(tags().WhereRaw("(id, id) in (?)", [][]int64{{1, 1}}).Exists(ctx))
	},
	func(ctx context.Context) error {
		return only(tags().WhereRaw("id in (?)", []map[string]int{{"id": 1}}).Exists(ctx))
	},
	func(ctx context.Context) error {
		return only(tags().WhereRaw("id in (?)", []generic{{1}}).Exists(ctx))
	},
	// A question mark in quotes is no placeholder. One in a comment is one to the
	// framework, and not to SQLite.
	func(ctx context.Context) error { return only(tags().WhereRaw("name = 'in (?)'", ids).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw("/* all? */ id in (?)", ids).Exists(ctx)) },
	func(ctx context.Context) error { return only(tags().WhereRaw("id in (?) /* all? */", ids).Exists(ctx)) },
}

// ofAny takes items of any type, such as bytes.
func ofAny[T any, S ~[]T](ctx context.Context, items []T, more S) error {
	if err := only(tags().WhereRaw("name in (?)", items).Exists(ctx)); err != nil {
		return err
	}

	return only(tags().WhereRaw("name in (?)", more).Exists(ctx))
}
