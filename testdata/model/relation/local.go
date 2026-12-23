package relation

import (
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

// Cases for the models declared in a function, whose names are as any other's.
func init() {
	Names = append(Names,
		func() {
			type row struct{ ID int64 }
			model.Query[row]().With("nope") // want `row has no relationship "nope": it has none, so tag a field such as model:"has_many"`
		},
	)
	Kinds = append(Kinds,
		func() {
			type row struct{ ID int64 }
			post := p
			model.Associate(&post, &row{ID: 1}, "user") // want `Post's user is a models\.User, but Associate was given a \*relation\.row`
		},
		func() {
			type row struct{ ID int64 }
			model.Query[Post]().WhereBelongsTo(&row{ID: 1}, "user") // want `Post's user refers to a models\.User, not a relation\.row`
		},
	)
}

// LocalUnsure holds calls on which the framework panics with the name of a
// type declared in a generic function, which holds T's type in brackets, as in
// relation.row[int]. The oracle doesn't run it.
func LocalUnsure[T any]() {
	type row struct{ ID int64 }
	post := p
	model.Query[row]().With("nope")
	model.Associate(&post, &row{ID: 1}, "user")
	model.Query[Post]().WhereBelongsTo(&row{ID: 1}, "user")
	model.Query[Post]().WhereBelongsTo(row{ID: 1}, "user")
	model.FindMorph[row](ctx, "posts", 1)
}
