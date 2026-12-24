package tag

import (
	"context"

	"go.laravel.com/model"

	"example.com/app/model/models"
)

type CoverFirstHop struct {
	ID       int64
	Comments []Comment `model:"has_many_through,through=posts.comments"` // want `CoverFirstHop has no relationship "posts": its relationships are comments`
}

type CoverBareHop struct {
	ID       int64
	Roles    []Role    `model:"has_many"`
	Comments []Comment `model:"has_many_through,through=roles.comments"` // want `Role has no relationship "comments": it has none, so tag a field such as model:"has_many"`
}

// CoverUnreadHop reaches its comments through NoKeyRow, which the analysis
// can't read as a model.
type CoverUnreadHop struct {
	ID       int64
	Rows     []NoKeyRow `model:"has_many"`
	Comments []Comment  `model:"has_many_through,through=rows.comments"`
}

// CoverUnreadMorph relates to NoKeyRow, which the analysis can't read as a
// model.
type CoverUnreadMorph struct {
	ID    int64
	Image *NoKeyRow `model:"morph_one,name=owner"`
}

// CoverPostRow is a join row whose relationships are Post's, which Post
// reports.
type CoverPostRow struct {
	Post
	Join Membership `model:"join"`
}

type CoverQualifiedEmbed struct {
	ID int64
	models.Address
	Note string `db:"note"`
}

type CoverScoped struct {
	ID   int64
	Name string
}

// CoverScopedQuery embeds a Builder, so it has its methods.
type CoverScopedQuery struct {
	model.Builder[CoverScoped]
}

type CoverScopedPlain struct {
	Name string
}

func (CoverScoped) hidden(q *model.Builder[CoverScoped]) *model.Builder[CoverScoped] { return q }

func (CoverScoped) TwoArgs(q, _ *model.Builder[CoverScoped]) *model.Builder[CoverScoped] { return q }

func (CoverScoped) Mixed(*model.Builder[CoverScoped]) *model.Builder[Post] { return nil }

func (CoverScoped) ByValue(q model.Builder[CoverScoped]) model.Builder[CoverScoped] { return q }

func (CoverScoped) Plain(q *CoverScopedPlain) *CoverScopedPlain { return q }

func (CoverScoped) Wrapped(q *CoverScopedQuery) *CoverScopedQuery { return q }

// Generic is a generic method, which reflect doesn't see.
func (CoverScoped) Generic[Q any](q *model.Builder[Q]) *model.Builder[Q] { return q }

type CoverGenericScope struct {
	ID    int64
	Items []CoverScoped `model:"has_many,scope=Generic"` // want `CoverGenericScope\.Items's tag has the option scope=Generic, so CoverScoped has the method func \(CoverScoped\) Generic\(q \*model\.Builder\[CoverScoped\]\) \*model\.Builder\[CoverScoped\](?<hint> \(CoverScoped has no method with this signature: declare it\))$`
}

type CoverHiddenScope struct {
	ID    int64
	Items []CoverScoped `model:"has_many,scope=hidden"` // want `CoverHiddenScope\.Items's tag has the option scope=hidden, so CoverScoped has the method func \(CoverScoped\) hidden\(q \*model\.Builder\[CoverScoped\]\) \*model\.Builder\[CoverScoped\](?<hint> \(the framework finds only an exported method: start its name with a capital\))$`
}

type CoverTwoArgScope struct {
	ID    int64
	Items []CoverScoped `model:"has_many,scope=TwoArgs"` // want `CoverTwoArgScope\.Items's tag has the option scope=TwoArgs, so CoverScoped has the method func \(CoverScoped\) TwoArgs\(q \*model\.Builder\[CoverScoped\]\) \*model\.Builder\[CoverScoped\](?<hint> \(CoverScoped has no method with this signature: declare it\))$`
}

type CoverMixedScope struct {
	ID    int64
	Items []CoverScoped `model:"has_many,scope=Mixed"` // want `CoverMixedScope\.Items's tag has the option scope=Mixed, so CoverScoped has the method func \(CoverScoped\) Mixed\(q \*model\.Builder\[CoverScoped\]\) \*model\.Builder\[CoverScoped\](?<hint> \(CoverScoped has no method with this signature: declare it\))$`
}

type CoverValueScope struct {
	ID    int64
	Items []CoverScoped `model:"has_many,scope=ByValue"` // want `CoverValueScope\.Items's tag has the option scope=ByValue, so CoverScoped has the method func \(CoverScoped\) ByValue\(q \*model\.Builder\[CoverScoped\]\) \*model\.Builder\[CoverScoped\](?<hint> \(CoverScoped has no method with this signature: declare it\))$`
}

type CoverPlainScope struct {
	ID    int64
	Items []CoverScoped `model:"has_many,scope=Plain"` // want `CoverPlainScope\.Items's tag has the option scope=Plain, so CoverScoped has the method func \(CoverScoped\) Plain\(q \*model\.Builder\[CoverScoped\]\) \*model\.Builder\[CoverScoped\](?<hint> \(CoverScoped has no method with this signature: declare it\))$`
}

type CoverWrappedScope struct {
	ID    int64
	Items []CoverScoped `model:"has_many,scope=Wrapped"`
}

// coverTableName's TableName doesn't return a constant, so no table is
// recorded for it.
type coverTableName int

func (coverTableName) TableName() string { panic("never called") }

// CoverPairEmbed embeds an instance with two type arguments.
type CoverPairEmbed struct {
	ID              int64
	Pair[int, Post] `model:"has_many"` // want `CoverPairEmbed\.Pair is a has_many relationship, so it's a slice of models, but it's a tag\.Pair\[int,example\.com/app/model/tag\.Post\]`
}

// CoverParenKind is written in parentheses, which declare the same type.
type CoverParenKind (struct {
	ID    int64
	Posts []Post `model:"hasmany"` // want `CoverParenKind\.Posts's tag is model:"hasmany", but a model tag is belongs_to, has_one, has_many, belongs_to_many, morph_to, morph_one, morph_many, morph_to_many, morphed_by_many, has_one_through, has_many_through, count, or an aggregate such as sum=posts\.votes`
})

// CoverParenKey is written in parentheses, and its relationship reads a
// column that it has no field for.
type CoverParenKey (struct {
	ID    int64
	Owner *Owner `model:"belongs_to,foreign_key=writer_id"` // want `the owner relationship reads CoverParenKey's writer_id column, but CoverParenKey has no field for it`
})

// CoverParenOK is written in parentheses, and has nothing to report.
type CoverParenOK (struct {
	ID    int64
	Posts []Post `model:"has_many"`
})

func init() {
	Triggers["CoverParenKind"] = func(context.Context) { model.Query[CoverParenKind]() }
	Triggers["CoverParenKey"] = func(context.Context) { model.Related[Owner](&CoverParenKey{ID: 1}, "owner") }
	Triggers["CoverParenOK"] = func(context.Context) { model.Query[CoverParenOK]().With("posts") }
	Triggers["CoverGenericScope"] = func(context.Context) { model.Query[CoverGenericScope]().Has("items") }
	Triggers["CoverPairEmbed"] = func(context.Context) { model.Query[CoverPairEmbed]() }
	Triggers["CoverFirstHop"] = func(context.Context) { model.Related[Comment](&CoverFirstHop{ID: 1}, "comments") }
	Triggers["CoverBareHop"] = func(context.Context) { model.Related[Comment](&CoverBareHop{ID: 1}, "comments") }
	// The framework can't read NoKeyRow as a model, so these triggers
	// only read the models' own tags.
	Triggers["CoverUnreadHop"] = func(context.Context) { model.Query[CoverUnreadHop]() }
	Triggers["CoverUnreadMorph"] = func(context.Context) { model.Query[CoverUnreadMorph]() }
	// Query panics on a join row, which is read through a relationship.
	Triggers["CoverPostRow"] = func(context.Context) {}
	Triggers["CoverQualifiedEmbed"] = func(context.Context) { model.Query[CoverQualifiedEmbed]() }
	Triggers["CoverScoped"] = func(context.Context) { model.Query[CoverScoped]() }
	Triggers["CoverScopedQuery"] = func(context.Context) {}
	Triggers["CoverScopedPlain"] = func(context.Context) {}
	Triggers["CoverHiddenScope"] = func(context.Context) { model.Query[CoverHiddenScope]().Has("items") }
	Triggers["CoverTwoArgScope"] = func(context.Context) { model.Query[CoverTwoArgScope]().Has("items") }
	Triggers["CoverMixedScope"] = func(context.Context) { model.Query[CoverMixedScope]().Has("items") }
	Triggers["CoverValueScope"] = func(context.Context) { model.Query[CoverValueScope]().Has("items") }
	Triggers["CoverPlainScope"] = func(context.Context) { model.Query[CoverPlainScope]().Has("items") }
	Triggers["CoverWrappedScope"] = func(context.Context) { model.Query[CoverWrappedScope]().Has("items") }
}
