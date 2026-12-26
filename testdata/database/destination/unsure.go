package destination

import (
	"context"

	"go.laravel.com/db"
)

var (
	// value holds a slice, and lists a slice of destinations.
	value any = people
	lists     = []any{people}
	// empty and none are pointers that nothing sets.
	empty *[]member
	none  *member
	// getInto is a method that a variable holds, which may be any function.
	getInto = (*db.Query).GetInto
)

// A getter is any type with a GetInto of the builder's shape.
type getter interface {
	GetInto(ctx context.Context, dst any) error
}

func given() (context.Context, any) { return ctx, people }

// Unsure are calls that the analyzer leaves alone, and on which the framework
// panics. The oracle doesn't run them.
var Unsure = []func() Built{
	func() Built { return ran{members().GetInto(ctx, value)} },
	func() Built { return ran{members().FirstInto(ctx, value)} },
	func() Built { return ran{members().GetInto(given())} },
	func() Built { return ran{getInto(members(), ctx, people)} },
	func() Built { return ran{getter(members()).GetInto(ctx, people)} },
	func() Built { return ran{db.SelectSets(ctx, lists, all)} },
	func() Built { return ran{db.SelectSets(ctx, append([]any{people}, &people), all)} },

	// The pointer is nil, and in a variable.
	func() Built { return ran{members().GetInto(ctx, empty)} },
	func() Built { return ran{members().FirstInto(ctx, (*member)(none))} },

	// The words aren't known: a struct literal in a type argument.
	func() Built { return ran{members().GetInto(ctx, box[struct{ X int }]{})} },
	// A type declared in a function has a number of the compiler's there.
	func() Built {
		type row struct{ ID int64 }
		return ran{members().GetInto(ctx, box[row]{})}
	},
}

// generic takes a value of any type, and a pointer to a slice of one. The
// oracle doesn't run it. %T prints row as destination.row with the types of T,
// L, and P in brackets.
func generic[T any, L []T, P *[]T | *[]string](one T, list L, into P) []Built {
	type row struct{ ID int64 }

	return []Built{
		ran{members().GetInto(ctx, row{})},
		ran{members().SoleInto(ctx, []row{})},
		ran{members().GetInto(ctx, one)},
		ran{members().GetInto(ctx, &one)},
		ran{members().GetInto(ctx, []T{one})},
		ran{members().GetInto(ctx, &list)},
		ran{members().GetInto(ctx, into)},
		ran{members().SoleInto(ctx, one)},
		ran{members().FirstInto(ctx, one)},
		ran{members().FirstInto(ctx, []T{one})},
	}
}
