package relation

import (
	"go.laravel.com/db"
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

// hintThread has two relationships that a User fits, and posts whose key it can set.
type hintThread struct {
	ID       int64
	AuthorID int64
	EditorID int64
	Author   *User  `model:"belongs_to"`
	Editor   *User  `model:"belongs_to"`
	Posts    []Post `model:"has_many,foreign_key=user_id"`
}

// hintKeyless has posts that have no field for its key.
type hintKeyless struct {
	ID    int64
	Posts []Post `model:"has_many"`
}

// hintText has a key that the posts can't hold, and hintName one that the notes can.
type hintText struct {
	ID    string
	Posts []Post `model:"has_many,foreign_key=user_id"`
}

// hintBranch is a tree, whose branches fit a parent and children.
type hintBranch struct {
	ID       int64
	ParentID *int64
	Parent   *hintBranch  `model:"belongs_to"`
	Children []hintBranch `model:"has_many,foreign_key=parent_id"`
}

// hintTeam has an owner, a member, and guests, who are all of one model.
type hintTeam struct {
	ID      int64
	OwnerID int64
	Owner   *hintMember  `model:"belongs_to"`
	Members []hintMember `model:"has_many"`
	Guests  []hintMember `model:"belongs_to_many"`
}

// hintShelf has models of a generic type, which the analyzers don't read.
type hintShelf struct {
	ID    int64
	Boxes []Box[int] `model:"has_many"`
}

// hintTwin has two relationships called user_id. The framework finds the last.
type hintTwin struct {
	ID     int64
	UserID *User  `model:"belongs_to"`
	UserId []Post `model:"has_many,foreign_key=user_id"`
}

type hintMember struct {
	ID         int64
	HintTeamID int64
}

type hintName string

type hintNamed struct {
	ID    hintName
	Notes []hintNote `model:"has_many"`
}

// hintPointed's key is a pointer.
type hintPointed struct {
	ID    int64
	Code  *string
	Notes []hintNote `model:"has_many,local_key=code,foreign_key=hint_named_id"`
}

type hintNote struct {
	ID          int64
	HintNamedID *string
}

// hintSmall has a number of another size as its key.
type hintSmall struct {
	ID    int32
	Posts []Post `model:"has_many,foreign_key=user_id"`
}

// hintOwned belongs to a NoID, which the framework can't read as a model.
type hintOwned struct {
	ID      int64
	OwnerID int64
	Owner   *NoID  `model:"belongs_to"`
	Posts   []Post `model:"has_many,foreign_key=user_id"`
	Items   []NoID `model:"has_many"`
}

// Cases for the hints after the framework's words, with each fix that they name. A want
// that ends in $ has none.
func init() {
	Names = append(Names,
		func() {
			model.Query[Image]().
				WithWhere("imageable", func(q *model.Builder[User]) *model.Builder[User] { return q.With("posts") }).
				WithWhere("imageable", func(q *model.Builder[Post]) *model.Builder[Post] { return q.With("comments") })
		},
		func() {
			model.Query[Image]().
				HasWhere("imageable", func(q *model.Builder[User]) *model.Builder[User] { return q.Has("posts") }).
				DoesntHaveWhere("imageable", func(q *model.Builder[Post]) *model.Builder[Post] { return q.Has("comments") })
		},
		func() { model.Query[User]().With("image.imageable.posts") },    // want `Image's imageable is a morph_to relationship, so "image\.imageable\.posts" can't load past it: load each model's relationships with WithWhere\("image\.imageable", func\(q \*model\.Builder\[M\]\) \*model\.Builder\[M\] \{ return q\.With\(\.\.\.\) \}\)(?<hint> \(M is a model that imageable holds: add a WithWhere for each\))$`
		func() { model.Query[Image]().Has("imageable.posts") },          // want `Image's imageable is a morph_to relationship, so "imageable\.posts" can't load past it: load each model's relationships with WithWhere\("imageable", func\(q \*model\.Builder\[M\]\) \*model\.Builder\[M\] \{ return q\.With\(\.\.\.\) \}\)(?<hint> \(M is a model that imageable holds: to filter, call HasWhere and q\.Has instead\))$`
		func() { model.Query[Image]().OrDoesntHave("imageable.posts") }, // want `Image's imageable is a morph_to relationship, so "imageable\.posts" can't load past it: load each model's relationships with WithWhere\("imageable", func\(q \*model\.Builder\[M\]\) \*model\.Builder\[M\] \{ return q\.With\(\.\.\.\) \}\)(?<hint> \(M is a model that imageable holds: to filter, call OrDoesntHaveWhere and q\.Has instead\))$`
		func() { model.Query[Image]().WithRequired("imageable.posts") }, // want `Image's imageable is a morph_to relationship, so "imageable\.posts" can't load past it: load each model's relationships with WithWhere\("imageable", func\(q \*model\.Builder\[M\]\) \*model\.Builder\[M\] \{ return q\.With\(\.\.\.\) \}\)$`
		func() { _ = model.Load(ctx, &i, "imageable.posts") },           // want `Image's imageable is a morph_to relationship, so "imageable\.posts" can't load past it: load each model's relationships with WithWhere\("imageable", func\(q \*model\.Builder\[M\]\) \*model\.Builder\[M\] \{ return q\.With\(\.\.\.\) \}\)$`
	)
	Related = append(Related,
		func() { model.Query[chkTeam]().HasWhere("roles", roles) },
		func() { model.Related[Post](&u, "roles") }, // want `User's roles are models\.UserRole models, but Related was given a function of a \*model\.Builder\[models\.Post\](?<hint> \(make the type argument of Related models\.UserRole, or name another relationship\))$`
		func() { model.Related[UserRole](&u, "roles") },
	)
	Kinds = append(Kinds,
		func() { _, _ = model.Query[Post]().WhereEq("id", 1).Update(ctx, db.Values{"user_id": u.ID}) },
		func() { _ = model.AttachTo(ctx, &p, "user", 1) },                          // want `AttachTo writes a join table, but Post's user is a belongs_to relationship, not belongs_to_many, morph_to_many, or morphed_by_many(?<hint> \(update Post's user_id instead\))$`
		func() { _ = model.AttachTo(ctx, &i, "imageable", 1) },                     // want `AttachTo writes a join table, but Image's imageable is a morph_to relationship, not belongs_to_many, morph_to_many, or morphed_by_many(?<hint> \(update Image's imageable_type and imageable_id instead\))$`
		func() { _ = model.AttachTo(ctx, &u, "image", 1) },                         // want `AttachTo writes a join table, but User's image is a morph_one relationship, not belongs_to_many, morph_to_many, or morphed_by_many(?<hint> \(update Image's imageable_type and imageable_id instead\))$`
		func() { _ = model.UpdateJoinRow(ctx, &u, 1, db.Values{"a": 1}, "posts") }, // want `UpdateJoinRow writes a join table, but User's posts is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many$`
		func() { _ = model.AttachTo(ctx, &u, "roles", 1, 2) },
		func() { _ = model.Attach(ctx, &u, []int{1}) },   // want `pass a relationship name to model\.AttachTo when using keys of type \[\]int$`
		func() { _ = model.Attach(ctx, &u, [16]byte{}) }, // want `pass a relationship name to model\.AttachTo when using keys of type \[16\]uint8(?<hint> \(call AttachTo: the relationship's name first, then the IDs\))$`
		func() { comment := c; _ = model.Relate(&p, &comment, "comments") },
		func() { model.Associate(&p, &u, "comments") }, // want `Associate reads a foreign key of the Post, but Post's comments is a has_many relationship, not belongs_to or morph_to(?<hint> \(name "user" instead, which refers to a models\.User\))$`
		func() { model.Associate(&i, u, "imageable") },
		func() { model.Associate(&u, &i, "image") },                           // want `Associate reads a foreign key of the User, but User's image is a morph_one relationship, not belongs_to or morph_to(?<hint> \(call Relate instead, which sets Image's imageable_type and imageable_id\))$`
		func() { model.Associate(&u, &Role{ID: 1}, "roles") },                 // want `Associate reads a foreign key of the User, but User's roles is a belongs_to_many relationship, not belongs_to or morph_to$`
		func() { model.Associate(&u, &c, "comments") },                        // want `Associate reads a foreign key of the User, but User's comments is a has_many_through relationship, not belongs_to or morph_to$`
		func() { model.Associate(&p, &i, "comments") },                        // want `Associate reads a foreign key of the Post, but Post's comments is a has_many relationship, not belongs_to or morph_to$`
		func() { model.Associate(&hintThread{ID: 1}, &u, "posts") },           // want `Associate reads a foreign key of the hintThread, but hintThread's posts is a has_many relationship, not belongs_to or morph_to$`
		func() { model.Associate(&hintOwned{ID: 1}, &NoID{}, "posts") },       // want `Associate reads a foreign key of the hintOwned, but hintOwned's posts is a has_many relationship, not belongs_to or morph_to$`
		func() { model.Associate(&hintKeyless{ID: 1}, &p, "posts") },          // want `Associate reads a foreign key of the hintKeyless, but hintKeyless's posts is a has_many relationship, not belongs_to or morph_to$`
		func() { model.Associate(&hintText{ID: "a"}, &p, "posts") },           // want `Associate reads a foreign key of the hintText, but hintText's posts is a has_many relationship, not belongs_to or morph_to$`
		func() { model.Associate(&hintSmall{ID: 1}, &p, "posts") },            // want `Associate reads a foreign key of the hintSmall, but hintSmall's posts is a has_many relationship, not belongs_to or morph_to(?<hint> \(call Relate instead, which sets Post's user_id\))$`
		func() { model.Associate(&hintNamed{ID: "a"}, &hintNote{}, "notes") }, // want `Associate reads a foreign key of the hintNamed, but hintNamed's notes is a has_many relationship, not belongs_to or morph_to(?<hint> \(call Relate instead, which sets hintNote's hint_named_id\))$`
		func() { model.Associate(&hintPointed{ID: 1}, &hintNote{}, "notes") }, // want `Associate reads a foreign key of the hintPointed, but hintPointed's notes is a has_many relationship, not belongs_to or morph_to(?<hint> \(call Relate instead, which sets hintNote's hint_named_id\))$`
		func() { _ = model.AttachTo(ctx, &hintOwned{ID: 1}, "items", 1) },     // want `AttachTo writes a join table, but hintOwned's items is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many$`
		func() { must(model.Relate(&hintPointed{Code: new("a")}, &hintNote{}, "notes")) },
		// A model that fits the named relationship and a parent has two fixes.
		func() { model.Associate(&hintBranch{ID: 1}, &hintBranch{ID: 2}, "parent") },
		func() { must(model.Relate(&hintBranch{ID: 1}, &hintBranch{ID: 2}, "children")) },
		func() { model.Associate(&hintBranch{ID: 1}, &hintBranch{ID: 2}, "children") },     // want `Associate reads a foreign key of the hintBranch, but hintBranch's children is a has_many relationship, not belongs_to or morph_to$`
		func() { model.Associate(&hintTeam{ID: 1}, &hintMember{ID: 1}, "members") },        // want `Associate reads a foreign key of the hintTeam, but hintTeam's members is a has_many relationship, not belongs_to or morph_to$`
		func() { model.Associate(&hintTeam{ID: 1}, &hintMember{ID: 1}, "guests") },         // want `Associate reads a foreign key of the hintTeam, but hintTeam's guests is a belongs_to_many relationship, not belongs_to or morph_to$`
		func() { _ = model.AttachTo(ctx, &hintShelf{ID: 1}, "boxes", 1) },                  // want `AttachTo writes a join table, but hintShelf's boxes is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many$`
		func() { model.Associate(&hintTwin{ID: 1}, &u, "user_id") },                        // want `Associate reads a foreign key of the hintTwin, but hintTwin's user_id is a has_many relationship, not belongs_to or morph_to$`
		func() { _, _ = model.Sync(ctx, &u, "posts", []int64{1}) },                         // want `Sync writes a join table, but User's posts is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many$`
		func() { _, _ = model.Toggle(ctx, &u, "posts", []int64{1}) },                       // want `Toggle writes a join table, but User's posts is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many$`
		func() { _ = model.AttachTo(ctx, &hintKeyless{ID: 1}, "posts", 1) },                // want `AttachTo writes a join table, but hintKeyless's posts is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many$`
		func() { _ = model.AttachTo(ctx, &u, "posts", &p) },                                // want `AttachTo writes a join table, but User's posts is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many(?<hint> \(update Post's user_id instead\))$`
		func() { _ = model.AttachTo(ctx, &u, "posts", Role{ID: 1}) },                       // want `AttachTo writes a join table, but User's posts is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many$`
		func() { _ = model.AttachTo(ctx, &hintTeam{ID: 1}, "members", hintMember{ID: 1}) }, // want `AttachTo writes a join table, but hintTeam's members is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many$`
		func() { _ = model.AttachTo(ctx, &i, "imageable", &u) },                            // want `AttachTo writes a join table, but Image's imageable is a morph_to relationship, not belongs_to_many, morph_to_many, or morphed_by_many(?<hint> \(update Image's imageable_type and imageable_id instead\))$`
		func() { _ = model.AttachTo(ctx, &i, "imageable", &c) },                            // want `AttachTo writes a join table, but Image's imageable is a morph_to relationship, not belongs_to_many, morph_to_many, or morphed_by_many$`
		func() { must(model.Relate(&hintSmall{ID: 1}, &Post{}, "posts")) },
		func() { must(model.Relate(&hintNamed{ID: "a"}, &hintNote{}, "notes")) },
		func() { must(model.Relate(&User{ID: 1}, &Image{}, "image")) },
	)
}

// must makes an error of the framework's a panic, which the oracle sees.
func must(err error) {
	if err != nil {
		panic("model: " + err.Error())
	}
}
