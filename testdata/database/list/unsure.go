package list

import (
	"go.laravel.com/db"
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

var (
	anything any = id
	// in is an In that a variable holds, which may be any function.
	in = db.In
	// whereIn is the same for WhereIn.
	whereIn = (*db.Query).WhereIn
)

// A whereIner is any type with a WhereIn of the builder's shape.
type whereIner interface {
	WhereIn(column string, values any) *db.Query
}

func one() (string, any) { return column, id }

// Unsure are calls that the analyzer leaves alone, and whose value the
// framework refuses. The oracle doesn't run them.
var Unsure = []func() Built{
	func() Built { return users().WhereIn("id", anything) },
	func() Built { return users().WhereIn(one()) },
	func() Built { return whereIn(users(), "id", id) },
	func() Built { return whereIner(users()).WhereIn("id", id) },
	func() Built { return users().WhereRaw("id in (?)", db.In(anything)) },
	func() Built { return users().WhereRaw("id in (?)", in(id)) },

	// The words aren't known: a struct literal in a type argument.
	func() Built { return users().WhereIn("id", box[struct{ X int }]{}) },
	// A type declared in a function has a number of the compiler's there.
	func() Built {
		type row struct{ ID int64 }
		return users().WhereIn("id", box[row]{})
	},

	// The column may be wrong.
	func() Built { return model.Query[Post]().WhereIn(column, id) },
	// The analyzers don't read the columns of an instance, or its schema.
	func() Built { return model.Query[Box[int]]().WhereIn("name", id) },
	func() Built { return rows(model.FindMany[Box[int]](ctx, id)) },
}

// generic takes a value and a model of any type. %T prints row as list.row
// with T's type in brackets.
func generic[T any](value T) []Built {
	type row struct{ ID int64 }

	return []Built{
		users().WhereIn("id", value),
		users().WhereIn("id", &value),
		users().WhereIn("id", []T{value}),
		users().WhereIn("id", row{1}),
		users().WhereIn("id", &row{1}),
		users().WhereIn("id", id), // want `WhereIn needs a slice or a subquery, but it was given int64`
		model.Query[T]().WhereIn("id", id),
		rows(model.Query[T]().FindMany(ctx, id)), // want `WhereIn needs a slice or a subquery, but it was given int64(?<hint> \(FindMany gives its keys to WhereIn: for one key, use Find\))$`
		rows(model.FindMany[T](ctx, id)),
	}
}

// later is a chain that fails before the call that is reported. The oracle
// doesn't run it, since the framework gives the first mistake's words, and
// the list's once that one is fixed.
func later() Built {
	return model.Query[Post]().
		Where("vots", "=", 1).
		WhereIn("user_id", id) // want `WhereIn needs a slice or a subquery, but it was given int64`
}

// unbound are values of db.In that no query binds. Each holds the error,
// which nothing returns.
var unbound = []db.Expr{
	db.In(id),                      // want `In needs a slice, but it was given int64`
	db.Raw("id in (1)", db.In(id)), // want `In needs a slice, but it was given int64`
}
