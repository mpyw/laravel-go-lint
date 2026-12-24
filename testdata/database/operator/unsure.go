package operator

import (
	"go.laravel.com/db"
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

var (
	list = "in"
	// where is a Where that a variable holds, which may be any function.
	where = (*db.Query).Where
)

// A wherer is any type with a Where of the builder's shape.
type wherer interface {
	Where(column, operator string, value any) *db.Query
}

func membership() (string, string, any) { return column, list, 1 }

// Unsure are calls that the analyzer leaves alone, and whose operator the
// framework refuses. The oracle doesn't run them.
var Unsure = []func() Built{
	func() Built { return users().Where("id", list, ids) },
	func() Built { return users().Where(membership()) },
	func() Built { return where(users(), "id", "in", ids) },
	func() Built {
		f := users().Where
		return f("id", "in", ids)
	},
	func() Built { return wherer(users()).Where("id", "in", ids) },

	// The column may be wrong, or name an embedded struct.
	func() Built { return model.Query[Post]().Where(column, "in", ids) },
	func() Built { return model.Query[Post]().WhereColumn("votes", "in", column) },
	func() Built { return model.Query[Post]().WhereRelation(column, "body", "in", "x") },
	// The column may be of the model's own table, whose name isn't known.
	func() Built { return model.Query[Tenant]().Where("tenants.name", "in", ids) },
	// The analyzers don't read the columns of an instance.
	func() Built { return model.Query[Box[int]]().Where("name", "in", ids) },
}

// generic takes any model, whose columns aren't known. Having checks no
// column.
func generic[T any]() []Built {
	return []Built{
		model.Query[T]().Where("id", "in", ids),
		model.Query[T]().Having("count(*)", "in", 1), // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	}
}

// later are chains that fail before the call that is reported. The oracle
// doesn't run them, since the framework gives the first mistake's words,
// and the operator's once that one is fixed.
var later = []func() Built{
	func() Built {
		return users().
			WhereIn("id", 1).      // want `WhereIn needs a slice or a subquery, but it was given int`
			Where("id", "in", ids) // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use WhereIn, which takes no operator\))$`
	},
	func() Built {
		return model.Query[Post]().
			Where("vots", "=", 1).
			Where("votes", "in", ids) // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use WhereIn, which takes no operator\))$`
	},
}
