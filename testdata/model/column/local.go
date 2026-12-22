package column

import (
	"go.laravel.com/db"
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

// Cases for the types declared in a function, whose names are as any other's.
func init() {
	Models = append(Models,
		func() {
			type row struct{ ID int64 }
			model.Query[row]().Where("nope", "=", 1) // want `row has no column "nope": its columns are id`
		},
		func() {
			type row struct{ Name string }
			model.Query[row]() // want `a model's key is its ID field, but column\.row has no ID column`
		},
	)
	Writes = append(Writes,
		func() {
			type row struct{ City string }
			_ = model.Update(ctx, &u, db.Values{"address": row{}}) // want `User's address is a models\.Address, which spans the columns address_\*, but it was given a column\.row`
		},
	)
}

// localJoin holds a join row, and embeds a model whose name holds a struct
// literal, which reflect prints in a way of its own.
type localJoin struct {
	Box[struct{ X int }]
	Join Membership `model:"join"`
}

// LocalUnsure holds calls on which the framework panics with the name of a
// type declared in a generic function, which holds T's type in brackets, as in
// column.row[int], or with another that the analysis can't tell. The oracle
// doesn't run it.
func LocalUnsure[T any]() {
	type row struct{ ID int64 }
	model.Query[row]().Where("nope", "=", 1)
	_ = model.Update(ctx, &u, db.Values{"address": row{}})
	model.Query[struct {
		Role
		Join row `model:"join"`
	}]()
	model.Query[localJoin]()
}
