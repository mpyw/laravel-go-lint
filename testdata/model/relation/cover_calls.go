package relation

import (
	"context"

	"go.laravel.com/model"

	. "example.com/app/model/models"
)

// Cases for the calls that check a type argument: FindMorph's interface,
// and the model that Relate is given.
func init() {
	Names = append(Names,
		func() { _, _ = model.FindMorph[User](ctx, "user", 1) },  // want `FindMorph's type argument is a morph_to relationship's interface, such as Commentable, but models\.User is a struct`
		func() { _, _ = model.FindMorph[*Post](ctx, "post", 1) }, // want `FindMorph's type argument is a morph_to relationship's interface, such as Commentable, but \*models\.Post is a ptr`
	)
	Related = append(Related,
		func() { _ = model.Relate(&u, &c, "posts") }, // want `User's posts are models\.Post models, but Relate was given a models\.Comment$`
		func() {
			comment := c
			_ = model.Relate(&p, &comment, "comments")
		},
	)
}

// CallsUnsure holds FindMorphs of an interface, which panic only when the
// application's Morphs list no model that implements it, and of a type
// parameter. The oracle doesn't run it.
func CallsUnsure[I any](ctx context.Context) {
	_, _ = model.FindMorph[Imageable](ctx, "user", 1)
	_, _ = model.FindMorph[I](ctx, "user", 1)
}
