// Package tag declares models with tags the framework can't read. Each
// type has a trigger in Triggers that makes the framework read the tag.
package tag

import (
	"context"

	"go.laravel.com/model"
)

type Post struct {
	ID       int64
	OwnerID  int64
	Title    string
	Votes    int64
	Owner    *Owner    `model:"belongs_to"`
	Comments []Comment `model:"has_many"`
	Latest   *Comment  `model:"has_one,of_many=latest"`
}

type Comment struct {
	ID     int64
	PostID int64
	Body   string
	Image  *Image `model:"morph_one,name=imageable"`
}

func (*Comment) isImageable() {}

type Owner struct {
	ID     int64
	Name   string
	Posts  []Post    `model:"has_many"`
	Thumbs []Comment `model:"has_many_through,through=posts.comments"`
	Total  *int64    `model:"sum=posts.votes"`
}

func (*Owner) isImageable() {}

type Imageable interface{ isImageable() }

type Image struct {
	ID            int64
	ImageableType string
	ImageableID   int64
	Imageable     Imageable `model:"morph_to"`
}

type Role struct {
	ID int64
}

type Membership struct {
	Level string
}

type OwnerRole struct {
	Role
	Join Membership `model:"join"`
}

type UnknownKind struct {
	ID    int64
	Posts []Post `model:"hasmany"` // want `UnknownKind\.Posts's tag is model:"hasmany", but a model tag is belongs_to, has_one, has_many, belongs_to_many, morph_to, morph_one, morph_many, morph_to_many, morphed_by_many, has_one_through, has_many_through, count, or an aggregate such as sum=posts\.votes`
}

type PointerForMany struct {
	ID    int64
	Posts *Post `model:"has_many"` // want `PointerForMany.Posts is a has_many relationship, so it's a slice of models, but it's a \*tag.Post`
}

type SliceForOne struct {
	ID    int64
	Owner []Owner `model:"belongs_to"` // want `SliceForOne.Owner is a belongs_to relationship, so it's a pointer to a model, but it's a \[\]tag.Owner`
}

type StructForMorph struct {
	ID        int64
	Imageable Owner `model:"morph_to"` // want `StructForMorph.Imageable is a morph_to relationship, so it's an interface that its models implement, such as Commentable, but it's a tag.Owner`
}

type UnknownOption struct {
	ID    int64
	Posts []Post `model:"has_many,foreignkey=owner_id"` // want `UnknownOption.Posts's tag has the option "foreignkey=owner_id", but a has_many relationship takes foreign_key, local_key, scope, each with a value`
}

type EmptyOption struct {
	ID    int64
	Posts []Post `model:"has_many,foreign_key="` // want `EmptyOption.Posts's tag has the option "foreign_key=", but a has_many relationship takes foreign_key, local_key, scope, each with a value`
}

type MorphToOption struct {
	ID            int64
	ImageableType string
	ImageableID   int64
	Imageable     Imageable `model:"morph_to,name=x"` // want `MorphToOption.Imageable's tag has the option "name=x", but a morph_to relationship takes no options`
}

type BadOfMany struct {
	ID     int64
	Latest *Post `model:"has_one,of_many=newest"` // want `BadOfMany.Latest's tag has the option of_many=newest, but of_many is latest, oldest, max:column, or min:column`
}

type MorphWithoutName struct {
	ID    int64
	Image *Image `model:"morph_one"` // want `MorphWithoutName.Image is a morph_one relationship, so its tag names the morph_to relationship or the join table's columns it reads, as in model:"morph_one,name=commentable"`
}

type OneHop struct {
	ID       int64
	Comments []Comment `model:"has_many_through,through=posts"` // want `OneHop\.Comments is a has_many_through relationship, so its tag names this model's relationship to the intermediate model and that model's relationship to the related model, as in model:"has_many_through,through=environments\.deployments"`
}

type JoinRowForMany struct {
	ID    int64
	Roles []OwnerRole `model:"has_many"` // want `JoinRowForMany.Roles is a has_many relationship, but tag.OwnerRole holds a join row, which only a belongs_to_many relationship has`
}

type BadCountName struct {
	ID    int64
	Posts []Post `model:"has_many"`
	Total *int   `model:"count"` // want `BadCountName.Total is a count, so its name is a relationship's followed by Count, such as CommentsCount for Comments`
}

type CountOfMorph struct {
	ID             int64
	ImageableType  string
	ImageableID    int64
	Imageable      Imageable `model:"morph_to"`
	ImageableCount *int      `model:"count"` // want `CountOfMorph.ImageableCount counts a morph_to relationship, which refers to one model, so it has no count: filter with Has instead`
}

type AggregateOfMissing struct {
	ID    int64
	Votes *int64 `model:"sum=posts.votes"` // want `AggregateOfMissing\.Votes is tagged model:"sum=posts\.votes", but an aggregate names a relationship and its model's column, as in sum=posts\.votes, or a relationship alone for exists, as in exists=posts`
}

type ExistsWithColumn struct {
	ID    int64
	Posts []Post `model:"has_many"`
	Any   bool   `model:"exists=posts.votes"` // want `ExistsWithColumn\.Any is tagged model:"exists=posts\.votes", but an aggregate names a relationship and its model's column, as in sum=posts\.votes, or a relationship alone for exists, as in exists=posts`
}

type SumOfString struct {
	ID    int64
	Posts []Post `model:"has_many"`
	Votes string `model:"sum=posts.votes"` // want `SumOfString.Votes is tagged model:"sum=posts.votes", so it's a number or a pointer to one, but it's a string`
}

type AvgOfInt struct {
	ID    int64
	Posts []Post `model:"has_many"`
	Votes *int64 `model:"avg=posts.votes"` // want `AvgOfInt.Votes is tagged model:"avg=posts.votes", so it's a float or a pointer to one, but it's a \*int64`
}

type EmbedOfString struct {
	ID   int64
	Tags string `db:",embed"` // want `EmbedOfString.Tags is tagged db:",embed", so it's a struct whose fields are columns, but it's a string`
}

type MissingForeignKey struct {
	ID    int64
	Owner *Owner `model:"belongs_to"` // want `the owner relationship reads MissingForeignKey's owner_id column, but MissingForeignKey has no field for it(?<hint> \(add the field OwnerID to MissingForeignKey, or name its column with foreign_key\))$`
}

type MissingOwnerKey struct {
	ID      int64
	OwnerID int64
	Owner   *Owner `model:"belongs_to,owner_key=slug"` // want `the owner relationship reads Owner's slug column, but Owner has no field for it`
}

type MissingLocalKey struct {
	ID    int64
	Posts []Post `model:"has_many,local_key=uuid"` // want `the posts relationship reads MissingLocalKey's uuid column, but MissingLocalKey has no field for it`
}

type MissingHop struct {
	ID       int64
	Owners   []Owner   `model:"has_many"`
	Comments []Comment `model:"has_many_through,through=owners.articles"` // want `Owner has no relationship "articles": its relationships are posts, thumbs`
}

type OfManyHop struct {
	ID     int64
	Posts  []Post  `model:"has_many"`
	Images []Image `model:"has_many_through,through=posts.latest"` // want `OfManyHop.Images reaches its models through Post's latest, which is a has_one relationship, but a through relationship reaches them through has_one, has_many, morph_one, or morph_many relationships without of_many`
}

type WrongHopModel struct {
	ID     int64
	Owners []Owner `model:"has_many"`
	Roles  []Role  `model:"has_many_through,through=owners.posts"` // want `WrongHopModel.Roles reads tag.Role models, but Owner's posts reads tag.Post models`
}

type MissingInverse struct {
	ID    int64
	Image *Image `model:"morph_one,name=pictured"` // want `Image has no relationship "pictured": its relationships are imageable`
}

type NotMorphInverse struct {
	ID       int64
	Comments []Comment `model:"morph_many,name=image"` // want `NotMorphInverse's comments names Comment's image, which is a morph_one relationship, not morph_to`
}

type NotImageable struct {
	ID     int64
	Images []Image `model:"morph_many,name=imageable"` // want `NotImageable's images reads Image's imageable, which holds a tag.Imageable, but \*tag.NotImageable doesn't implement tag.Imageable`
}

type MissingAggregateColumn struct {
	ID    int64
	Posts []Post `model:"has_many"`
	Votes *int64 `model:"sum=posts.vots"` // want `Post has no column "vots": its columns are id, owner_id, title, votes`
}

type MissingScope struct {
	ID    int64
	Posts []Post `model:"has_many,scope=Featured"` // want `MissingScope.Posts's tag has the option scope=Featured, so Post has the method func \(Post\) Featured\(q \*model.Builder\[Post\]\) \*model.Builder\[Post\](?<hint> \(Post has no method with this signature: declare it\))$`
}

type WrongScope struct {
	ID    int64
	Posts []Post `model:"has_many,scope=Titled"` // want `WrongScope\.Posts's tag has the option scope=Titled, so Post has the method func \(Post\) Titled\(q \*model\.Builder\[Post\]\) \*model\.Builder\[Post\](?<hint> \(Post has no method with this signature: declare it\))$`
}

type GoodScope struct {
	ID    int64
	Posts []Post `model:"has_many,scope=Voted"`
}

func (Post) Voted(q *model.Builder[Post]) *model.Builder[Post] { return q.Where("votes", ">", 0) }

func (*Post) Titled(q *model.Builder[Comment]) *model.Builder[Comment] { return q }

type MissingOfManyColumn struct {
	ID  int64
	Top *Post `model:"has_one,of_many=max:score"` // want `Post has no column "score": its columns are id, owner_id, title, votes`
}

type BrokenWithCount struct {
	ID         int64
	Posts      []Post `model:"has_many,foreign_key"` // want `BrokenWithCount\.Posts's tag has the option "foreign_key", but a has_many relationship takes foreign_key, local_key, scope, each with a value`
	PostsCount *int   `model:"count"`
}

type RepeatedOption struct {
	ID    int64
	Posts []Post `model:"has_many,foreign_key=bad,foreign_key=owner_id"`
}

type UnknownKindOptions struct {
	ID    int64
	Posts []Post `model:"has_mny,foreign_key=owner_id"` // want `UnknownKindOptions\.Posts's tag is model:"has_mny", but a model tag is belongs_to, has_one, has_many, belongs_to_many, morph_to, morph_one, morph_many, morph_to_many, morphed_by_many, has_one_through, has_many_through, count, or an aggregate such as sum=posts\.votes`
}

type AnyEmbed struct {
	ID    int64
	Extra any `db:",embed"` // want `AnyEmbed\.Extra is tagged db:",embed", so it's a struct whose fields are columns, but it's a interface \{\}`
}

// Cyclic embeds a pointer to itself, so the framework's db.Fields recurses
// until the stack overflows. Its trigger doesn't run it.
type Cyclic struct {
	ID   int64
	Name string `db:"name"`
	*Cyclic
}

// cyclicEmbeds embeds an unexported pointer to itself, which db.Fields
// skips but the framework's embedsOf follows forever.
type cyclicEmbeds struct {
	ID int64 `db:"id"`
	*cyclicEmbeds
}

// Loop spans LoopPart's columns, and LoopPart embeds a pointer to Loop, so
// db.Fields reads the two in turn forever.
type Loop struct {
	ID   int64
	Part LoopPart `db:",embed"`
}

type LoopPart struct {
	*Loop
}

// NoKeyEmbed has no ID, but db.Fields panics on its embed first.
type NoKeyEmbed struct {
	Name  string
	Extra int `db:",embed"` // want `NoKeyEmbed\.Extra is tagged db:",embed", so it's a struct whose fields are columns, but it's a int`
}

type BothKeys struct {
	ID string `db:",uuid,ulid"` // want `BothKeys\.ID can't be tagged with both uuid and ulid`
}

type ULIDInt struct {
	ID int64 `db:",ulid"` // want `ULIDInt\.ID is tagged db:",ulid", so its type must be string \(or a defined string type\), not int64`
}

type UUIDBytes struct {
	ID [16]byte `db:",uuid"` // want `UUIDBytes\.ID is tagged db:",uuid", so its type must be uuid\.UUID or string, not \[16\]uint8`
}

type ULIDKey struct {
	ID string `db:",ulid"`
}

type EmbedMembership struct {
	Level int `db:",embed"` // want `EmbedMembership\.Level is tagged db:",embed", so it's a struct whose fields are columns, but it's a int`
}

// EmbedMemberRole's join row has a tag db.Fields panics on, which is
// EmbedMembership's to report. Its trigger doesn't run it.
type EmbedMemberRole struct {
	Role
	Join EmbedMembership `model:"join"`
}

type BytesForMany struct {
	ID   int64
	Tags []byte `model:"has_many"` // want `BytesForMany\.Tags is a has_many relationship, so it's a slice of models, but it's a \[\]uint8`
}

type LiteralForOne struct {
	ID    int64
	Owner struct{ Name string } `model:"belongs_to"` // want `LiteralForOne\.Owner is a belongs_to relationship, so it's a pointer to a model, but it's a struct \{ Name string \}`
}

type MethodsForOne struct {
	ID    int64
	Owner interface{ Name() string } `model:"belongs_to"` // want `MethodsForOne\.Owner is a belongs_to relationship, so it's a pointer to a model, but it's a interface \{ Name\(\) string \}`
}

type FuncForOne struct {
	ID    int64
	Owner func(rune) `model:"has_one"` // want `FuncForOne\.Owner is a has_one relationship, so it's a pointer to a model, but it's a func\(int32\)`
}

type Pair[K, V any] struct {
	ID int64
}

type InstanceForMany struct {
	ID    int64
	Pairs Pair[int, Post] `model:"has_many"` // want `InstanceForMany\.Pairs is a has_many relationship, so it's a slice of models, but it's a tag\.Pair\[int,example\.com/app/model/tag\.Post\]`
}

// GenericLocal declares a model whose field depends on T, which the
// framework reads as whatever T is.
func GenericLocal[T any]() {
	type row struct {
		ID    int64
		Owner *T `model:"belongs_to"`
		Extra T  `db:",embed"`
	}
	model.Query[row]().With("owner")
}

// Triggers make the framework read each type's tags, by the type's name.
var Triggers = map[string]func(ctx context.Context){
	"Post":       func(context.Context) { model.Query[Post]().With("owner", "comments.image", "latest") },
	"Owner":      func(context.Context) { model.Query[Owner]().With("posts", "thumbs").WithSum("posts", "votes") },
	"Comment":    func(context.Context) { model.Related[Image](&Comment{ID: 1}, "image") },
	"Image":      func(context.Context) { model.Query[Image]().With("imageable") },
	"Role":       func(context.Context) { model.Query[Role]() },
	"Membership": func(context.Context) {},
	"OwnerRole":  func(context.Context) {},

	"UnknownKind":        func(context.Context) { model.Query[UnknownKind]() },
	"PointerForMany":     func(context.Context) { model.Query[PointerForMany]() },
	"SliceForOne":        func(context.Context) { model.Query[SliceForOne]() },
	"StructForMorph":     func(context.Context) { model.Query[StructForMorph]() },
	"UnknownOption":      func(context.Context) { model.Query[UnknownOption]() },
	"EmptyOption":        func(context.Context) { model.Query[EmptyOption]() },
	"MorphToOption":      func(context.Context) { model.Query[MorphToOption]() },
	"BadOfMany":          func(context.Context) { model.Query[BadOfMany]() },
	"MorphWithoutName":   func(context.Context) { model.Query[MorphWithoutName]() },
	"OneHop":             func(context.Context) { model.Query[OneHop]() },
	"JoinRowForMany":     func(context.Context) { model.Query[JoinRowForMany]() },
	"BadCountName":       func(context.Context) { model.Query[BadCountName]() },
	"CountOfMorph":       func(context.Context) { model.Query[CountOfMorph]() },
	"AggregateOfMissing": func(context.Context) { model.Query[AggregateOfMissing]() },
	"ExistsWithColumn":   func(context.Context) { model.Query[ExistsWithColumn]() },
	"SumOfString":        func(context.Context) { model.Query[SumOfString]() },
	"AvgOfInt":           func(context.Context) { model.Query[AvgOfInt]() },
	"EmbedOfString":      func(context.Context) { model.Query[EmbedOfString]() },

	"MissingForeignKey": func(context.Context) { model.Related[Owner](&MissingForeignKey{ID: 1}, "owner") },
	"MissingOwnerKey": func(context.Context) {
		model.Query[MissingOwnerKey]().WhereBelongsTo(&Owner{ID: 1}, "owner")
	},
	"MissingLocalKey":        func(context.Context) { model.Related[Post](&MissingLocalKey{ID: 1}, "posts") },
	"MissingHop":             func(context.Context) { model.Related[Comment](&MissingHop{ID: 1}, "comments") },
	"OfManyHop":              func(context.Context) { model.Related[Image](&OfManyHop{ID: 1}, "images") },
	"WrongHopModel":          func(context.Context) { model.Related[Role](&WrongHopModel{ID: 1}, "roles") },
	"MissingInverse":         func(context.Context) { model.Related[Image](&MissingInverse{ID: 1}, "image") },
	"NotMorphInverse":        func(context.Context) { model.Related[Comment](&NotMorphInverse{ID: 1}, "comments") },
	"NotImageable":           func(context.Context) { model.Related[Image](&NotImageable{ID: 1}, "images") },
	"MissingAggregateColumn": func(context.Context) { model.Query[MissingAggregateColumn]().WithSum("posts", "vots") },
	"MissingScope":           func(context.Context) { model.Query[MissingScope]().Has("posts") },
	"WrongScope":             func(context.Context) { model.Query[WrongScope]().Has("posts") },
	"GoodScope":              func(context.Context) { model.Query[GoodScope]().Has("posts") },
	"MissingOfManyColumn":    func(context.Context) { model.Related[Post](&MissingOfManyColumn{ID: 1}, "top") },
	"BrokenWithCount":        func(context.Context) { model.Query[BrokenWithCount]().WithCount("posts") },
	"RepeatedOption":         func(context.Context) { model.Related[Post](&RepeatedOption{ID: 1}, "posts") },
	"UnknownKindOptions":     func(context.Context) { model.Query[UnknownKindOptions]() },
	"AnyEmbed":               func(context.Context) { model.Query[AnyEmbed]() },

	"Cyclic":          func(context.Context) {},
	"cyclicEmbeds":    func(context.Context) {},
	"Loop":            func(context.Context) {},
	"LoopPart":        func(context.Context) {},
	"NoKeyEmbed":      func(context.Context) { model.Query[NoKeyEmbed]() },
	"BothKeys":        func(context.Context) { model.Query[BothKeys]() },
	"ULIDInt":         func(context.Context) { model.Query[ULIDInt]() },
	"UUIDBytes":       func(context.Context) { model.Query[UUIDBytes]() },
	"ULIDKey":         func(context.Context) { model.Query[ULIDKey]() },
	"EmbedMembership": func(context.Context) { model.Query[EmbedMembership]() },
	"EmbedMemberRole": func(context.Context) {},
	"BytesForMany":    func(context.Context) { model.Query[BytesForMany]() },
	"LiteralForOne":   func(context.Context) { model.Query[LiteralForOne]() },
	"MethodsForOne":   func(context.Context) { model.Query[MethodsForOne]() },
	"FuncForOne":      func(context.Context) { model.Query[FuncForOne]() },
	"Pair":            func(context.Context) {},
	"InstanceForMany": func(context.Context) { model.Query[InstanceForMany]() },
}

// NoKeyRow has no ID, so the framework never reads it as a model, nor
// its relationships.
type NoKeyRow struct {
	Name  string
	Owner *Owner `model:"belongs_to"`
}

type QualifiedAggregate struct {
	ID    int64
	Posts []Post `model:"has_many"`
	Votes *int64 `model:"sum=posts.posts.votez"` // want `Post has no column "votez": its columns are id, owner_id, title, votes`
}

type OtherTableAggregate struct {
	ID    int64
	Posts []Post `model:"has_many"`
	Votes *int64 `model:"sum=posts.comments.votes"`
}

type PathOfMany struct {
	ID  int64
	Top *Post `model:"has_one,of_many=max:votez->x"` // want `Post has no column "votez": its columns are id, owner_id, title, votes`
}

// ScopedBox is generic, so the analysis can't read the model of a
// relationship to it.
type ScopedBox[V any] struct {
	ID int64
}

func (ScopedBox[V]) Pub(q *model.Builder[ScopedBox[V]]) *model.Builder[ScopedBox[V]] { return q }

type GenericScope struct {
	ID    int64
	Boxes []ScopedBox[int] `model:"has_many,scope=Pub"`
}

type PointerScope struct {
	ID    int64
	Posts []Post `model:"has_many,scope=Pointed"` // want `a model is a struct value with an ID field, not a pointer: use tag.Post instead of \*tag.Post`
}

func (Post) Pointed(q *model.Builder[*Post]) *model.Builder[*Post] { return q }

// UnnamedScope relates to a type without a name, which reflect names "".
type UnnamedScope struct {
	ID    int64
	Items []struct{ ID int64 } `model:"has_many,scope=Pub"`
}

func init() {
	// The framework can't read NoKeyRow as a model, and the analysis leaves
	// UnnamedScope alone, so neither has a trigger that reads them.
	Triggers["NoKeyRow"] = func(context.Context) {}
	Triggers["UnnamedScope"] = func(context.Context) {}
	Triggers["QualifiedAggregate"] = func(context.Context) {
		model.Query[QualifiedAggregate]().WithSum("posts", "posts.votez")
	}
	Triggers["OtherTableAggregate"] = func(context.Context) {
		model.Query[OtherTableAggregate]().WithSum("posts", "comments.votes")
	}
	Triggers["PathOfMany"] = func(context.Context) { model.Related[Post](&PathOfMany{ID: 1}, "top") }
	Triggers["ScopedBox"] = func(context.Context) { model.Query[ScopedBox[int]]() }
	Triggers["GenericScope"] = func(context.Context) { model.Query[GenericScope]().Has("boxes") }
	Triggers["PointerScope"] = func(context.Context) { model.Query[PointerScope]().Has("posts") }
}
