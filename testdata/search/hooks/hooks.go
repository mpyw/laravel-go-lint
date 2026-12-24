// Package hooks holds the cases of the methods of the models that an application
// lists as searchable. Each of those with a report stops the boot.
package hooks

import (
	"context"
	"net/url"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"example.com/app/search/models"
)

// Fields are those of each model here.
type Fields struct {
	ID    int64
	Title string `search:"text"`
}

// Bare are the fields of a model with a document.
type Bare struct {
	ID    int64
	Title string
}

// These have a SearchDocument that the framework doesn't take.
type (
	NoContext  struct{ Bare }
	Spread     struct{ Bare }
	OtherParam struct{ Bare }
	NoError    struct{ Bare }
	NotError   struct{ Bare }
	NoStruct   struct{ Bare }
	Promoted   struct{ NoError }
	Mapped     struct{ Bare }
	Queried    struct{ Bare }
)

// Rows is a document that is no struct.
type Rows map[string]string

// A Document is what the index holds.
type Document struct {
	Title string `search:"text"`
}

// SearchDocument takes no context.
func (NoContext) SearchDocument() (Document, error) { return Document{}, nil }

// SearchDocument takes any number of contexts.
func (Spread) SearchDocument(...context.Context) (Document, error) { return Document{}, nil }

// SearchDocument takes something else.
func (OtherParam) SearchDocument(string) (Document, error) { return Document{}, nil }

// SearchDocument returns no error.
func (*NoError) SearchDocument(context.Context) Document { return Document{} }

// SearchDocument returns something else than an error.
func (NotError) SearchDocument(context.Context) (Document, bool) { return Document{}, false }

// SearchDocument returns a pointer.
func (NoStruct) SearchDocument(context.Context) (*Document, error) { return nil, nil }

// SearchDocument returns a map with a name.
func (Mapped) SearchDocument(context.Context) (Rows, error) { return nil, nil }

// SearchDocument returns a map of another package.
func (Queried) SearchDocument(context.Context) (url.Values, error) { return nil, nil }

// These have a document whose tags the framework doesn't take.
type (
	Untagged   struct{ Bare }
	Mistagged  struct{ Bare }
	KeyedText  struct{ Bare }
	SelfTitled struct{ Bare }
)

// SearchDocument gives a struct without tags.
func (Untagged) SearchDocument(context.Context) (Bare, error) { return Bare{}, nil }

// SearchDocument gives a struct with a wrong tag.
func (Mistagged) SearchDocument(context.Context) (struct {
	Title string `search:"text"`
	Tags  []int  `search:"filterable"`
}, error) {
	panic("no document")
}

// A KeyedDocument holds the key in the key's column.
type KeyedDocument struct {
	Key  string `db:"id" search:"text"`
	Body string `search:"text"`
}

// SearchDocument gives a struct that matches the key.
func (KeyedText) SearchDocument(context.Context) (KeyedDocument, error) {
	return KeyedDocument{}, nil
}

// SearchDocument gives the model itself.
func (s SelfTitled) SearchDocument(context.Context) (SelfTitled, error) { return s, nil }

// These have a SearchIndexed that the framework doesn't take.
type (
	NoBuilder    struct{ Fields }
	OtherBuilder struct{ Fields }
	NoResult     struct{ Fields }
	ByValue      struct{ Fields }
)

// SearchIndexed takes a query.
func (NoBuilder) SearchIndexed(q *db.Query) *db.Query { return q }

// SearchIndexed takes a builder of another model.
func (OtherBuilder) SearchIndexed(q *model.Builder[models.Post]) *model.Builder[models.Post] {
	return q
}

// SearchIndexed returns nothing.
func (*NoResult) SearchIndexed(*model.Builder[NoResult]) {}

// SearchIndexed takes the builder itself.
func (ByValue) SearchIndexed(q model.Builder[ByValue]) model.Builder[ByValue] { return q }

// These have another method that the framework doesn't take.
type (
	WideDimensions struct{ Fields }
	AskedInput     struct{ Fields }
	BytesInput     struct{ Fields }
	Failing        struct{ Fields }
	OtherEvent     struct{ Fields }
	OtherModel     struct{ Fields }
	OwnEvent       struct{ Fields }
	NoEvent        struct{ Fields }
)

// SearchEmbeddingDimensions returns another integer.
func (WideDimensions) SearchEmbeddingDimensions() int64 { return 1536 }

// SearchEmbeddingDimensions gives the input a model.
func (AskedInput) SearchEmbeddingDimensions() int { return 1536 }

// SearchEmbeddingInput takes a context.
func (AskedInput) SearchEmbeddingInput(context.Context) string { return "" }

// SearchEmbeddingDimensions gives the input a model.
func (BytesInput) SearchEmbeddingDimensions() int { return 1536 }

// SearchEmbeddingInput returns bytes.
func (BytesInput) SearchEmbeddingInput() []byte { return nil }

// SearchNeedsReindex returns an error.
func (Failing) SearchNeedsReindex(model.Updated[Failing]) error { return nil }

// SearchNeedsReindex takes another event.
func (OtherEvent) SearchNeedsReindex(model.Created[OtherEvent]) bool { return true }

// SearchNeedsReindex takes the event of another model.
func (OtherModel) SearchNeedsReindex(model.Updated[models.Post]) bool { return true }

// An Event has the fields of the framework's.
type Event struct {
	Model   OwnEvent
	Changes []model.Change
}

// SearchNeedsReindex takes an event of the application's own.
func (OwnEvent) SearchNeedsReindex(Event) bool { return true }

// SearchNeedsReindex takes nothing.
func (NoEvent) SearchNeedsReindex() bool { return true }

// These are right.
type (
	Whole    struct{ Bare }
	Pointed  struct{ Fields }
	Aliased  struct{ Fields }
	Typed    struct{ Fields }
	Unknown  struct{ Fields }
	Subclass struct{ Fields }
)

type (
	// A Count and a Text have names of their own, and so has a Flag.
	Count int
	Text  string
	Flag  bool
	// These are other names of the framework's types.
	Context        = context.Context
	AliasedBuilder = *model.Builder[Aliased]
	AliasedEvent   = model.Updated[Aliased]
)

// SearchDocument gives what the index holds, with the key.
func (Whole) SearchDocument(Context) (struct {
	Key  int64  `db:"id" search:"filterable"`
	Text string `search:"text"`
}, error) {
	panic("no document")
}

// SearchIndexed keeps every row.
func (*Pointed) SearchIndexed(q *model.Builder[Pointed]) *model.Builder[Pointed] { return q }

// SearchEmbeddingDimensions is the size of an embedding.
func (*Pointed) SearchEmbeddingDimensions() int { return 1536 }

// SearchEmbeddingInput is the text of an embedding.
func (*Pointed) SearchEmbeddingInput() string { return "" }

// SearchNeedsReindex is always true.
func (*Pointed) SearchNeedsReindex(model.Updated[Pointed]) bool { return true }

// SearchIndexed keeps every row.
func (Aliased) SearchIndexed(q AliasedBuilder) AliasedBuilder { return q }

// SearchEmbeddingDimensions is the size of an embedding.
func (Aliased) SearchEmbeddingDimensions() Count { return 1536 }

// SearchEmbeddingInput is the text of an embedding.
func (Aliased) SearchEmbeddingInput() Text { return "" }

// SearchNeedsReindex is always true.
func (Aliased) SearchNeedsReindex(AliasedEvent) Flag { return true }

// SearchIndexed has a type parameter, so reflect doesn't list it.
func (Typed) SearchIndexed[T any](q T) T { return q }

// SearchIndex has no signature that the framework refuses. It ignores this one.
func (Unknown) SearchIndex() int { return 1 }

// A Query has the methods of a builder.
type Query struct{ model.Builder[Subclass] }

// SearchIndexed takes a struct that embeds the builder.
func (Subclass) SearchIndexed(q *Query) *Query { return q }

// Lists are the lists of an application.
var Lists = []func() laravel.Options{
	func() laravel.Options {
		return laravel.Options{Searchable: []any{NoContext{}}} // want `hooks.NoContext's SearchDocument has the wrong signature: it's func \(NoContext\) SearchDocument\(ctx context.Context\) \(NoContextDocument, error\), returning a struct with search tags(?<hint> \(declare SearchDocument with this signature, not the one it has now\))$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{Spread{}}} // want `hooks.Spread's SearchDocument has the wrong signature: it's func \(Spread\) SearchDocument\(ctx context.Context\) \(SpreadDocument, error\), returning a struct with search tags(?<hint> \(declare SearchDocument with this signature, not the one it has now\))$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{OtherParam{}}} // want `hooks.OtherParam's SearchDocument has the wrong signature: it's func \(OtherParam\) SearchDocument\(ctx context.Context\) \(OtherParamDocument, error\), returning a struct with search tags(?<hint> \(declare SearchDocument with this signature, not the one it has now\))$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{NoError{}}} // want `hooks.NoError's SearchDocument has the wrong signature: it's func \(NoError\) SearchDocument\(ctx context.Context\) \(NoErrorDocument, error\), returning a struct with search tags(?<hint> \(declare SearchDocument with this signature, not the one it has now\))$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{NotError{}}} // want `hooks.NotError's SearchDocument has the wrong signature: it's func \(NotError\) SearchDocument\(ctx context.Context\) \(NotErrorDocument, error\), returning a struct with search tags(?<hint> \(declare SearchDocument with this signature, not the one it has now\))$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{NoStruct{}}} // want `hooks.NoStruct's SearchDocument has the wrong signature: it's func \(NoStruct\) SearchDocument\(ctx context.Context\) \(NoStructDocument, error\), returning a struct with search tags(?<hint> \(declare SearchDocument with this signature, not the one it has now\))$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{Mapped{}}} // want `hooks.Mapped's SearchDocument has the wrong signature: it's func \(Mapped\) SearchDocument\(ctx context.Context\) \(MappedDocument, error\), returning a struct with search tags(?<hint> \(make hooks\.Rows a struct\))$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{Queried{}}} // want `hooks.Queried's SearchDocument has the wrong signature: it's func \(Queried\) SearchDocument\(ctx context.Context\) \(QueriedDocument, error\), returning a struct with search tags(?<hint> \(declare SearchDocument with this signature, not the one it has now\))$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{Promoted{}}} // want `hooks.Promoted's SearchDocument has the wrong signature: it's func \(Promoted\) SearchDocument\(ctx context.Context\) \(PromotedDocument, error\), returning a struct with search tags(?<hint> \(declare SearchDocument with this signature, not the one it has now\))$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{models.Review{}}} // want `models.Review's SearchDocument has the wrong signature: it's func \(Review\) SearchDocument\(ctx context.Context\) \(ReviewDocument, error\), returning a struct with search tags(?<hint> \(declare SearchDocument with this signature, not the one it has now\))$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{Untagged{}}} // want `hooks.Bare has no field that a search matches: tag the fields to search with search:"text", search:"prefix", or search:"fulltext", such as a Title string field`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{Mistagged{}}} // want `struct { Title string "search:\\"text\\""; Tags \[\]int "search:\\"filterable\\"" }.Tags is a \[\]int, which an index can't hold: tag a string, number, bool, or time.Time field$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{KeyedText{}}} // want `hooks.KeyedDocument.Key is the model's key, which a search doesn't match as text: remove its text, prefix, or fulltext tag, and look a row up by its key in your handler when a query is an ID`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{SelfTitled{}}} // want `hooks.SelfTitled has no field that a search matches: tag the fields to search with search:"text", search:"prefix", or search:"fulltext", such as a Title string field`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{NoBuilder{}}} // want `hooks.NoBuilder's SearchIndexed has the wrong signature: it's func \(NoBuilder\) SearchIndexed\(q \*model.Builder\[NoBuilder\]\) \*model.Builder\[NoBuilder\](?<hint> \(declare SearchIndexed with this signature, not the one it has now\))$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{OtherBuilder{}}} // want `hooks.OtherBuilder's SearchIndexed has the wrong signature: it's func \(OtherBuilder\) SearchIndexed\(q \*model.Builder\[OtherBuilder\]\) \*model.Builder\[OtherBuilder\](?<hint> \(declare SearchIndexed with this signature, not the one it has now\))$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{NoResult{}}} // want `hooks.NoResult's SearchIndexed has the wrong signature: it's func \(NoResult\) SearchIndexed\(q \*model.Builder\[NoResult\]\) \*model.Builder\[NoResult\](?<hint> \(declare SearchIndexed with this signature, not the one it has now\))$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{ByValue{}}} // want `hooks.ByValue's SearchIndexed has the wrong signature: it's func \(ByValue\) SearchIndexed\(q \*model.Builder\[ByValue\]\) \*model.Builder\[ByValue\](?<hint> \(declare SearchIndexed with this signature, not the one it has now\))$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{WideDimensions{}}} // want `hooks.WideDimensions's SearchEmbeddingDimensions has the wrong signature: it's func \(WideDimensions\) SearchEmbeddingDimensions\(\) int(?<hint> \(declare SearchEmbeddingDimensions with this signature, not the one it has now\))$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{AskedInput{}}} // want `hooks.AskedInput's SearchEmbeddingInput has the wrong signature: it's func \(AskedInput\) SearchEmbeddingInput\(\) string(?<hint> \(declare SearchEmbeddingInput with this signature, not the one it has now\))$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{BytesInput{}}} // want `hooks.BytesInput's SearchEmbeddingInput has the wrong signature: it's func \(BytesInput\) SearchEmbeddingInput\(\) string(?<hint> \(declare SearchEmbeddingInput with this signature, not the one it has now\))$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{Failing{}}} // want `hooks.Failing's SearchNeedsReindex has the wrong signature: it's func \(Failing\) SearchNeedsReindex\(e model.Updated\[Failing\]\) bool(?<hint> \(declare SearchNeedsReindex with this signature, not the one it has now\))$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{OtherEvent{}}} // want `hooks.OtherEvent's SearchNeedsReindex has the wrong signature: it's func \(OtherEvent\) SearchNeedsReindex\(e model.Updated\[OtherEvent\]\) bool(?<hint> \(declare SearchNeedsReindex with this signature, not the one it has now\))$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{OtherModel{}}} // want `hooks.OtherModel's SearchNeedsReindex has the wrong signature: it's func \(OtherModel\) SearchNeedsReindex\(e model.Updated\[OtherModel\]\) bool(?<hint> \(declare SearchNeedsReindex with this signature, not the one it has now\))$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{OwnEvent{}}} // want `hooks.OwnEvent's SearchNeedsReindex has the wrong signature: it's func \(OwnEvent\) SearchNeedsReindex\(e model.Updated\[OwnEvent\]\) bool(?<hint> \(declare SearchNeedsReindex with this signature, not the one it has now\))$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{NoEvent{}}} // want `hooks.NoEvent's SearchNeedsReindex has the wrong signature: it's func \(NoEvent\) SearchNeedsReindex\(e model.Updated\[NoEvent\]\) bool(?<hint> \(declare SearchNeedsReindex with this signature, not the one it has now\))$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{Whole{}, Pointed{}, Aliased{}, Typed{}, Unknown{}, Subclass{}}}
	},
}
