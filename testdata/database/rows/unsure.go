package rows

import "go.laravel.com/db"

// A wrong is a struct that the framework panics on, since its field isn't one
// that can be embedded.
type wrong struct {
	Name string `db:",embed"`
}

type box[T any] struct{ V T }

func both() (any, string) { return one, "nam" }

// Unsure are calls that the analyzer leaves alone, and that the framework
// refuses. The oracle doesn't run them.
var Unsure = []func() Built{
	// The rows are of an interface type.
	func() Built { return insert(db.Rows(any(list), "nam")) },
	func() Built { return insert(db.Rows([]any{one}, "nam")) },
	func() Built { return insert(db.Rows(both())) },
	// The names aren't constants, or are in a slice.
	func() Built { return insert(db.Rows(list, column+"s", "nam")) },
	func() Built { return insert(db.Rows(list, []string{"nam"}...)) },
	// Rows that a map, an array, or a pointer to a pointer holds.
	func() Built { return insert(db.Rows([]db.Values{{"name": "a"}}, "nam")) },
	func() Built { return insert(db.Rows(pair{one, one}, "nam")) },
	func() Built { p := &one; return insert(db.Rows([]**user{&p}, "nam")) },
	// The words of the type aren't known, or the framework panics on it.
	func() Built { return insert(db.Rows([]box[struct{ X int }]{{}}, "v2")) },
	func() Built { return insert(db.Rows([]wrong{{}}, "nam")) },
}

// ofAny takes rows of any type.
func ofAny[T any](items []T) Built { return insert(db.Rows(items, "nam")) }
