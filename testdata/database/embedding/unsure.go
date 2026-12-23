package embedding

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
)

var anything any = wide

func one() (string, any) { return column, wide }

// Unsure are calls that the analyzer leaves alone, and whose value the
// framework refuses. The oracle doesn't run them.
var Unsure = []func() Built{
	func() Built { return docs().OrderByVectorDistance("embedding", anything) },
	func() Built { return docs().OrderByVectorDistance(one()) },
	// The words aren't known: a struct literal in a type argument.
	func() Built { return docs().OrderByVectorDistance("embedding", box[struct{ X int }]{}) },
	// The column may be wrong.
	func() Built { return posts().OrderByVectorDistance(column, wide) },
}

// generic takes a value and a model of any type.
func generic[T any](value T) []Built {
	return []Built{
		docs().OrderByVectorDistance("embedding", value),
		docs().OrderByVectorDistance("embedding", []T{value}),
		docs().OrderByVectorDistance("embedding", db.Raw("")), // want `OrderByVectorDistance expects a string, db\.Vector, or \[\]float32, got db\.Expr`
		model.Query[T]().OrderByVectorDistance("id", wide),
	}
}
