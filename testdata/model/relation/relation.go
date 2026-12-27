package relation

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

func posts(q *model.Builder[Post]) *model.Builder[Post]          { return q }
func comments(q *model.Builder[Comment]) *model.Builder[Comment] { return q }
func roles(q *model.Builder[Role]) *model.Builder[Role]          { return q }
func userRoles(q *model.Builder[UserRole]) *model.Builder[UserRole] {
	return q
}
func users(q *model.Builder[User]) *model.Builder[User] { return q }

const typo = "postz"

var (
	ctx        = context.Background()
	u          = User{ID: 1}
	p          = Post{ID: 1, UserID: 1}
	c          = Comment{ID: 1, PostID: 1}
	i          = Image{ID: 1}
	name       = "posts"
	names      = []string{"posts"}
	column     = "votes"
	parent any = &u
)

// Use makes the cases run on ctx.
func Use(c context.Context) { ctx = c }

// Names are the cases that each run one call.
var Names = []func(){
	func() { model.Query[User]().With("posts", "posts.comments", "image.imageable", "country") },
	func() { model.Query[User]().With("postz") },            // want `User has no relationship "postz": its relationships are country, posts, roles, image, comments(?<hint> \(did you mean "posts"\?\))$`
	func() { model.Query[User]().With("posts.coments") },    // want `Post has no relationship "coments": its relationships are user, comments(?<hint> \(did you mean "comments"\?\))$`
	func() { model.Query[User]().With(typo) },               // want `User has no relationship "postz": its relationships are country, posts, roles, image, comments(?<hint> \(did you mean "posts"\?\))$`
	func() { model.Query[User]().With("zzz") },              // want `User has no relationship "zzz": its relationships are country, posts, roles, image, comments$`
	func() { model.Query[Country]().With("users") },         // want `Country has no relationship "users": it has none, so tag a field such as model:"has_many"`
	func() { model.Query[Dup]().With("ownr_id.posts") },     // want `Dup has no relationship "ownr_id": its relationships are owner_id, owner_id$`
	func() { model.Query[Image]().With("imageable.posts") }, // want `Image's imageable is a morph_to relationship, so "imageable\.posts" can't load past it: load each model's relationships with WithWhere\("imageable", func\(q \*model\.Builder\[M\]\) \*model\.Builder\[M\] \{ return q\.With\(\.\.\.\) \}\)(?<hint> \(M is a model that imageable holds: add a WithWhere for each\))$`
	func() { model.Query[User]().With(name) },
	func() { model.Query[User]().With(names...) },
	func() { model.Query[User]().Has("posts.comments").DoesntHave("roles").OrHas("image") },
	func() { model.Query[User]().Has("posts.user.postz") }, // want `User has no relationship "postz": its relationships are country, posts, roles, image, comments(?<hint> \(did you mean "posts"\?\))$`
	func() { model.Query[User]().OrderByCount("posts") },
	func() {
		model.Query[User]().OrderBySum("posts", "votes").OrderByAvg("posts", "votes").OrderByMinDesc("posts", "votes").OrderByMax("posts", "votes")
	},
	func() { model.Query[User]().OrderBySumDesc("postz", "votes") }, // want `User has no relationship "postz": its relationships are country, posts, roles, image, comments(?<hint> \(did you mean "posts"\?\))$`
	func() { model.Query[User]().HasCount("posts", ">=", 2).HasCount("posts", "!=", 0) },
	func() { model.Query[User]().HasCount("posts", "like", 2) },           // want `a count compares with =, <>, <, <=, >, or >=, not "like"`
	func() { model.Query[User]().HasCountWhere("posts", "=>", 2, posts) }, // want `a count compares with =, <>, <, <=, >, or >=, not "=>"`
	func() { _ = model.Load(ctx, &u, "posts.comments", "comment") },       // want `User has no relationship "comment": its relationships are country, posts, roles, image, comments(?<hint> \(did you mean "comments"\?\))$`
	func() { _ = model.LoadMany(ctx, []User{u}, "roles") },
	// WithRequired calls Has, then With, and WithRequiredWhere calls
	// HasWhere, then WithWhere.
	func() { model.Query[User]().WithRequired("posts").WithRequiredWhere("posts", posts) },
	func() { model.Query[User]().WithRequired("postz") },                // want `User has no relationship "postz": its relationships are country, posts, roles, image, comments(?<hint> \(did you mean "posts"\?\))$`
	func() { model.Query[User]().WithRequiredWhere("posts", comments) }, // want `User's posts are models.Post models, but HasWhere was given a function of a \*model.Builder\[models.Comment\]`
}

// Related are the cases that each run one call.
var Related = []func(){
	func() { model.Query[User]().HasWhere("posts", posts) },
	func() { model.Query[User]().HasWhere("posts.comments", comments) },
	func() { model.Query[User]().HasWhere("posts", comments) }, // want `User's posts are models.Post models, but HasWhere was given a function of a \*model.Builder\[models.Comment\]$`
	func() { model.Query[User]().HasWhere("roles", roles) },
	func() { model.Query[User]().HasWhere("roles", userRoles) },
	func() { model.Query[Image]().HasWhere("imageable", users) },
	func() { model.Query[Image]().HasWhere("imageable", comments) },                               // want `the imageable relationship holds a models.Imageable, but HasWhere was given a function of a \*model.Builder\[models.Comment\], and \*models.Comment doesn't implement models.Imageable`
	func() { model.Query[User]().WithWhere("posts", posts).OrDoesntHaveWhere("posts", comments) }, // want `User's posts are models.Post models, but DoesntHaveWhere was given a function of a \*model.Builder\[models.Comment\]`
	func() { _ = model.LoadWhere(ctx, &u, "posts", comments) },                                    // want `User's posts are models.Post models, but WithWhere was given a function of a \*model.Builder\[models.Comment\]`
	func() {},
	func() { model.Related[Post](&u, "posts") },
	func() { model.Related[Comment](&u, "posts") },  // want `User's posts are models.Post models, but Related was given a function of a \*model.Builder\[models.Comment\](?<hint> \(make the type argument of Related models\.Post, or name another relationship\))$`
	func() { model.Related[User](&i, "imageable") }, // want `Image's imageable is a morph_to relationship, which Related can't query: load it with model\.Load, or read it with model\.FindMorph`
	func() { model.Related[Comment](&u, "comments") },
	func() {},
	func() { _ = model.CreateRelated(ctx, &u, &p, "posts") },
	func() { _ = model.CreateRelated(ctx, &u, &c, "posts") },     // want `User's posts are models.Post models, but CreateRelated was given a models.Comment`
	func() { _ = model.CreateRelated(ctx, &p, &u, "user") },      // want `CreateRelated creates a model whose row refers to the Post, but Post's user is the Post's foreign key: create the User with model.Create, then set the key`
	func() { _ = model.CreateRelated(ctx, &i, &u, "imageable") }, // want `CreateRelated creates a model whose row refers to the Image, but Image's imageable is the Image's own type and key columns: create the parent with model\.Create, then set it with model\.Associate`
	func() { _ = model.Relate(&p, &u, "user") },                  // want `Relate sets a foreign key that refers to the Post, but Post's user is the Post's own foreign key: use Associate$`
	func() { _ = model.Relate(&u, &p, "posts") },
	// Without a name, the framework picks the relationship that holds R.
	func() { model.Related[Post](&u) },
	func() { _ = model.Relate(&u, &p) },
	func() { _ = model.CreateRelated(ctx, &u, &p) },
	func() { model.Related[Post](&u, "posts", "posts") },                    // want `pass at most one relationship name to model\.Related`
	func() { _ = model.Relate(&u, &p, "posts", "posts") },                   // want `pass at most one relationship name to model\.Relate`
	func() { _ = model.CreateRelated(ctx, &u, &p, "posts", "posts") },       // want `pass at most one relationship name to model\.CreateRelated`
	func() { _ = model.CreateManyRelated(ctx, &u, []Post{p}, "posts", "") }, // want `pass at most one relationship name to model\.CreateManyRelated`
}

// Kinds are the cases that each run one call.
var Kinds = []func(){
	func() { _ = model.AttachTo(ctx, &u, "roles", 1) },
	func() { _ = model.AttachTo(ctx, &u, "posts", 1) },           // want `AttachTo writes a join table, but User's posts is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many(?<hint> \(update Post's user_id instead\))$`
	func() { _, _ = model.DetachFrom(ctx, &u, "posts", 1) },      // want `DetachFrom writes a join table, but User's posts is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many$`
	func() { _, _ = model.AttachMissingTo(ctx, &u, "posts", 1) }, // want `AttachMissingTo writes a join table, but User's posts is a has_many relationship, not belongs_to_many, morph_to_many, or morphed_by_many(?<hint> \(update Post's user_id instead\))$`
	// Without a name, the framework infers the relationship from the
	// models it is given, which keys aren't.
	func() { _ = model.Attach(ctx, &u, Role{ID: 1}) },
	func() { _ = model.AttachWith(ctx, &u, map[*Role]db.Values{{ID: 1}: {}}) },
	func() { _ = model.Attach(ctx, &u, 1) },                                          // want `pass a relationship name to model\.AttachTo when using keys of type int(?<hint> \(call AttachTo: the relationship's name first, then the IDs\))$`
	func() { _, _ = model.Detach(ctx, &u, "roles") },                                 // want `pass a relationship name to model\.DetachFrom when using keys of type string(?<hint> \(call DetachFrom: the relationship's name first, then the IDs\))$`
	func() { _, _ = model.AttachMissing(ctx, &u, int64(1)) },                         // want `pass a relationship name to model\.AttachMissingTo when using keys of type int64(?<hint> \(call AttachMissingTo: the relationship's name first, then the IDs\))$`
	func() { _ = model.AttachWith(ctx, &u, map[int]db.Values{1: {}}) },               // want `pass a relationship name to model\.AttachWith when using keys of type int$`
	func() { _, _ = model.AttachMissingWith(ctx, &u, map[int]db.Values{1: {}}) },     // want `pass a relationship name to model\.AttachMissingWith when using keys of type int`
	func() { _ = model.UpdateJoinRow(ctx, &u, 1, db.Values{}) },                      // want `pass a relationship name to model\.UpdateJoinRow when using keys of type int`
	func() { _ = model.AttachWith(ctx, &u, map[int]db.Values{1: {}}, "roles", "x") }, // want `pass at most one relationship name to model\.AttachWith`
	func() { _, _ = model.Sync(ctx, &u, "comments", []int{1}) },                      // want `Sync writes a join table, but User's comments is a has_many_through relationship, not belongs_to_many, morph_to_many, or morphed_by_many$`
	func() {},
	func() { model.Associate(&p, &u, "user") },
	func() { model.Associate(&p, u, "user") },
	func() { model.Associate(&p, &c, "comments") }, // want `Associate reads a foreign key of the Post, but Post's comments is a has_many relationship, not belongs_to or morph_to(?<hint> \(call Relate instead, which sets Comment's post_id\))$`
	func() { model.Associate(&p, &c, "user") },     // want `Post's user is a models.User, but Associate was given a \*models.Comment`
	func() { model.Associate(&i, &u, "imageable") },
	func() { model.Associate(&i, p, "imageable") },
	func() { model.Associate(&i, &c, "imageable") }, // want `Image's imageable holds a models.Imageable, but Associate was given a \*models.Comment, which doesn't implement it`
	func() { _ = model.Associated(&u, "posts") },    // want `Associated reads a foreign key of the User, but User's posts is a has_many relationship, not belongs_to or morph_to$`
	// Associate checks the parent before it finds the relationship.
	func() { model.Associate(&p, &u) },
	func() { model.Associate(&p, 1, "user") },          // want `Associate takes a model or a non-nil pointer to a model, but was given int`
	func() { model.Associate(&p, nil, "zzz") },         // want `Associate takes a model or a non-nil pointer to a model, but was given <nil>`
	func() { model.Associate(&p, &u, "user", "user") }, // want `pass at most one relationship name to model\.Associate`
	func() {},
	func() { model.Query[Post]().WhereBelongsTo(&u, "user") },
	func() { model.Query[Post]().WhereBelongsTo(u, "user") },        // want `WhereBelongsTo takes a non-nil pointer to a parent model, but was given models.User`
	func() { model.Query[Post]().WhereBelongsTo(&c, "user") },       // want `Post's user refers to a models.User, not a models.Comment`
	func() { model.Query[Post]().OrWhereBelongsTo(&c, "comments") }, // want `OrWhereBelongsTo keeps models by a belongs_to or morph_to relationship, but Post's comments is has_many: query the related models with model\.Related`
	func() { model.Query[Image]().WhereBelongsTo(&u, "imageable") },
	func() { model.Query[Image]().WhereBelongsTo(&c, "imageable") }, // want `Image's imageable refers to a models.Imageable, which \*models.Comment doesn't implement`
	func() { model.Query[Post]().WhereBelongsTo(parent, "user") },
	func() { model.Query[Post]().WhereBelongsTo(nil, "user") }, // want `WhereBelongsTo takes a non-nil pointer to a parent model, but was given <nil>`
	// WhereBelongsTo checks the parent before it finds the relationship.
	func() { model.Query[Post]().WhereBelongsTo(&u) },
	func() { model.Query[Post]().WhereBelongsTo(u, "zzz") },              // want `WhereBelongsTo takes a non-nil pointer to a parent model, but was given models.User`
	func() { model.Query[Post]().OrWhereBelongsTo(&u, "user", "user") },  // want `pass at most one relationship name to OrWhereBelongsTo`
	func() { model.Query[Image]().OrderBySum("imageable", "votes") },     // want `Image's imageable is a morph_to relationship, which refers to one model, so it has no sum to order by`
	func() { model.Query[Image]().OrderByAvgDesc("imageable", "votes") }, // want `Image's imageable is a morph_to relationship, which refers to one model, so it has no avg to order by`
	func() { model.Query[Image]().OrderByMin("imageable", "votes") },     // want `Image's imageable is a morph_to relationship, which refers to one model, so it has no min to order by`
	func() { model.Query[Image]().OrderByMaxDesc("imageable", "votes") }, // want `Image's imageable is a morph_to relationship, which refers to one model, so it has no max to order by`
	func() { model.Query[Image]().OrderByCountDesc("imageable") },        // want `Image's imageable is a morph_to relationship, which refers to one model, so it has no count to order by`
	func() { model.Query[Image]().OrderByCount("imageable") },            // want `Image's imageable is a morph_to relationship, which refers to one model, so it has no count to order by`
	// Both of Twin's relationships are user_id, and the framework finds
	// the last, a belongs_to_many.
	func() { _ = model.AttachTo(ctx, &twin, "user_id", 1) },
	func() { model.Associate(&twin, &u, "user_id") }, // want `Associate reads a foreign key of the Twin, but Twin's user_id is a belongs_to_many relationship, not belongs_to or morph_to$`
}

// Twin has two relationships whose names are user_id in snake case.
type Twin struct {
	ID     int64
	UserID *User  `model:"belongs_to"`
	UserId []User `model:"belongs_to_many"`
}

var twin = Twin{ID: 1}

// Aggregates are the cases that each run one call.
var Aggregates = []func(){
	func() { model.Query[User]().WithCount("posts").WithSum("posts", "votes").WithExists("roles") },
	func() { model.Query[Post]().WithCount("user") },         // want "Post's user has no count field: add UserCount \\*int `json:\"user_count,omitzero\" model:\"count\"`"
	func() { model.Query[User]().WithSum("posts", "title") }, // want `User has no field for the sum of its posts: add a field tagged model:"sum=posts.title"`
	func() { model.Query[User]().WithAvg("posts", "votes") }, // want `User has no field for the avg of its posts: add a field tagged model:"avg=posts.votes"`
	func() { model.Query[User]().WithExists("posts") },       // want `User has no field for the exists of its posts: add a field tagged model:"exists=posts"`
	func() { model.Query[User]().WithSum("posts", column) },
	func() { model.Query[User]().WithCountWhere("posts", posts) },
	func() { model.Query[User]().WithCountWhere("posts", comments) }, // want `User's posts are models\.Post models, but WithCountWhere was given a function of a \*model\.Builder\[models\.Comment\]`
	func() { model.Query[Image]().WithCount("imageable") },           // want `Image's imageable is a morph_to relationship, which refers to one model, so it has no count: filter with Has instead`
	func() { _ = model.LoadCount(ctx, &u, "posts", "roles") },        // want "User's roles has no count field: add RolesCount \\*int `json:\"roles_count,omitzero\" model:\"count\"`"
	func() { _ = model.LoadSum(ctx, &u, "posts", "votes") },
	func() { model.Query[User]().WithSum("posts", "nosuch") }, // want `User has no field for the sum of its posts: add a field tagged model:"sum=posts.nosuch"`
	func() { localRow[User]() },
}

// localRow reads a model declared inside a generic function, whose fields
// depend on T.
func localRow[T any]() {
	type row struct {
		ID    int64
		Owner *T `model:"belongs_to"`
	}
	model.Query[row]().With("owner")
}

func Generic[T any](ctx context.Context, m *T) {
	model.Query[T]().With("anything")
	_ = model.Load(ctx, m, "anything")
}

// Cases for the order of the relationship checks: a parent before the
// kind, a through relationship's write before R, a path before its count
// operator, and the fix of a segment before a morph_to relationship.
func init() {
	Kinds = append(Kinds,
		func() { model.Query[Post]().WhereBelongsTo(1, "comments") },   // want `WhereBelongsTo takes a non-nil pointer to a parent model, but was given int`
		func() { model.Query[Post]().OrWhereBelongsTo(c, "comments") }, // want `OrWhereBelongsTo takes a non-nil pointer to a parent model, but was given models.Comment`
		func() { model.Query[Image]().WhereBelongsTo(&p, "imageable") },
		func() { _ = model.CreateRelated(ctx, &u, &c, "comments") },           // want `CreateRelated writes through User's comments, but a through relationship only reads: write through Post's comments relationship instead`
		func() { _ = model.Relate(&u, &p, "comments") },                       // want `Relate writes through User's comments, but a through relationship only reads: write through Post's comments relationship instead`
		func() { model.Query[Image]().WhereRelationEq("imageable", "id", 1) }, // want `Image's imageable is a morph_to relationship, which can point to different tables: filter it with HasWhere\[Model\]\("imageable", \.\.\.\)`
		func() { model.Query[User]().WhereRelation("posts.user", "name", "=", "x") },
	)
	Names = append(Names,
		func() { model.Query[Image]().HasCount("imageable", ">", 0) },              // want `Image's imageable is a morph_to relationship, which refers to one model, so it has no count: filter with Has instead`
		func() { model.Query[Image]().HasCount("imageable", "like", 0) },           // want `a count compares with =, <>, <, <=, >, or >=, not "like"`
		func() { model.Query[Image]().HasCountWhere("imageable", ">=", 1, users) }, // want `Image's imageable is a morph_to relationship, which refers to one model, so it has no count: filter with Has instead`
		func() { model.Query[User]().HasCountWhere("posts", "like", 2, comments) }, // want `User's posts are models.Post models, but HasCountWhere was given a function of a \*model.Builder\[models.Comment\]`
		func() { model.Query[Image]().With("imageabl.posts") },                     // want `Image has no relationship "imageabl": its relationships are imageable$`
		func() { model.Query[Image]().With("imageabl") },                           // want `Image has no relationship "imageabl": its relationships are imageable(?<hint> \(did you mean "imageable"\?\))$`
	)
}

// orderDraft belongs to a NoID, which the framework can't read as a model.
type orderDraft struct {
	ID      int64
	OwnerID int64
	Owner   *NoID `model:"belongs_to"`
}

// orderBadTag has a tag the framework can't read.
type orderBadTag struct {
	ID int64
	X  int `model:"nope"`
}

// OrderUnsure holds calls on which the framework panics, or may, before
// the check a report would name, so the analyzers report none of them.
// The oracle doesn't run it.
func OrderUnsure[R any](r *R) {
	var joinRow UserRole
	model.Associate(&joinRow, &u, "nope")
	_ = model.Associated(&joinRow, "nope")
	_ = model.Relate(&joinRow, &p, "nope")
	_ = model.CreateRelated(ctx, &joinRow, &p, "nope")
	_ = model.CreateRelated(ctx, &p, r, "user")
	_ = model.CreateRelated(ctx, &orderDraft{ID: 1}, &NoID{}, "owner")
	model.Query[User]().HasWhere("posts", func(q *model.Builder[orderBadTag]) *model.Builder[orderBadTag] { return q })
	model.Query[User]().HasCount(name, "like", 2)
	model.Query[User]().HasCountWhere("posts", "like", 2, func(q *model.Builder[R]) *model.Builder[R] { return q })
	model.Query[Post]().WhereBelongsTo(parent, "comments")
}
