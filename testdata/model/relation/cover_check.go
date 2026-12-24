package relation

import (
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

// chkTeam has many Roles, which have no join row.
type chkTeam struct {
	ID    int64
	Roles []Role `model:"has_many"`
}

// chkBox is generic, so the analyzers can't read chkBox[int].
type chkBox[V any] struct {
	ID         int64
	ChkShelfID int64
	PostID     int64
	Value      V
	Post       *Post `model:"belongs_to"`
}

type chkShelf struct {
	ID    int64
	Boxes []chkBox[int] `model:"has_many"`
}

// chkBadTag has a tag that the framework can't read.
type chkBadTag struct {
	ID int64
	X  int `model:"nope"`
}

// chkThrough's comments go through a relationship it doesn't have, and
// its items through a model that the framework can't read.
type chkThrough struct {
	ID       int64
	Bad      []chkBadTag `model:"has_many"`
	Comments []Comment   `model:"has_many_through,through=nope.comments"`
	Items    []Comment   `model:"has_many_through,through=bad.comments"`
}

var chkJoinRow UserRole

// Cases for the paths through the call checks that the other cases miss:
// an explicit list of type arguments, a join row's model, a path through
// a model that can't be read, R's join row, the function that OrHasWhere
// names, and a parent of an interface type.
func init() {
	Names = append(Names,
		func() { _ = model.Load(ctx, &chkJoinRow, "nope") }, // want `Role has no relationship "nope": it has none, so tag a field such as model:"has_many"`
		func() { model.Query[chkShelf]().With("boxes.post") },
	)
	Related = append(Related,
		func() { model.Query[chkTeam]().HasWhere("roles", userRoles) }, // want `models.UserRole holds a join row, but chkTeam's roles is a has_many relationship, which has none(?<hint> \(use models\.Role, which has no join row\))$`
		func() { model.Query[User]().OrHasWhere("posts", comments) },   // want `User's posts are models.Post models, but HasWhere was given a function of a \*model.Builder\[models.Comment\]`
	)
	Kinds = append(Kinds,
		func() { _ = model.AttachWith[User, int](ctx, &u, nil, "posts") }, // want `AttachWith writes a join table, but User's posts is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many(?<hint> \(update Post's user_id instead\))$`
		func() {
			post := p
			model.Associate(&post, parent, "user")
		},
	)
}

// ChkUnsure holds calls on which the framework panics reading a model, on
// a tag that modeltag reports where it is declared, before the check a
// report would name. The oracle doesn't run it.
func ChkUnsure() {
	_ = model.CreateRelated(ctx, &chkThrough{ID: 1}, &c, "comments")
	_ = model.CreateRelated(ctx, &chkThrough{ID: 1}, &c, "items")
}

// ChkRelatedUnsure holds calls the analyzer can't decide: Related reads
// R's schema first, which panics on chkBadTag's tag and can't be read for
// a type parameter, the number of names spread into a call is known only
// at run time, and a parent whose type argument is a struct literal prints in
// words the analysis doesn't spell. The oracle doesn't run it.
func ChkRelatedUnsure[V any](names []string) {
	model.Related[chkBadTag](&u, "nope")
	model.Related[V](&u, "nope")
	model.Related[Post](&u, names...)
	post := p
	model.Associate(&post, Strs[struct{ X int }]{}, "user")
}
