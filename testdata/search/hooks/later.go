package hooks

import (
	"go.laravel.com"
	"go.laravel.com/model"
)

// A Mixed has a wrong tag, and two wrong methods. The boot names the tag first, and
// then one method at a time.
type Mixed struct {
	ID    int64
	Title string `search:"txt"`
}

// SearchEmbeddingDimensions returns nothing.
func (Mixed) SearchEmbeddingDimensions() {}

// SearchNeedsReindex takes nothing.
func (Mixed) SearchNeedsReindex() bool { return true }

// A Both has a SearchDocument that would give its tags. Those of the model aren't
// read then.
type Both struct {
	ID    int64
	Title string `search:"txt"`
}

// SearchDocument takes no context.
func (Both) SearchDocument() Document { return Document{} }

// SearchEmbeddingInput returns nothing.
func (Both) SearchEmbeddingInput() {}

// A Broken can't be read as a model, so the builder that starts a query of it panics.
type Broken struct{ Name string }

// A Lost has a SearchIndexed of such a builder.
type Lost struct{ Fields }

// SearchIndexed takes a builder of a Broken.
func (Lost) SearchIndexed(q *model.Builder[Broken]) *model.Builder[Broken] { return q }

// A Generic is generic, so nothing reads it.
type Generic[T any] struct {
	ID    int64
	Value T
}

// SearchDocument takes no context.
func (Generic[T]) SearchDocument() Document { return Document{} }

// Later has reports that the boot gives once others are fixed.
func Later() laravel.Options {
	return laravel.Options{Searchable: []any{
		Mixed{}, // want `hooks.Mixed.Title has the search tag option "txt", which isn't one of text, prefix, fulltext, weight=N with N at least 1, filterable, and sortable(?<hint> \(did you mean "text"\?\))$` `hooks.Mixed's SearchEmbeddingDimensions has the wrong signature: it's func \(Mixed\) SearchEmbeddingDimensions\(\) int(?<hint> \(declare SearchEmbeddingDimensions with this signature, not the one it has now\))$` `hooks.Mixed's SearchNeedsReindex has the wrong signature: it's func \(Mixed\) SearchNeedsReindex\(e model.Updated\[Mixed\]\) bool(?<hint> \(declare SearchNeedsReindex with this signature, not the one it has now\))$`
		Both{},  // want `hooks.Both's SearchDocument has the wrong signature: it's func \(Both\) SearchDocument\(ctx context.Context\) \(BothDocument, error\), returning a struct with search tags(?<hint> \(declare SearchDocument with this signature, not the one it has now\))$` `hooks.Both's SearchEmbeddingInput has the wrong signature: it's func \(Both\) SearchEmbeddingInput\(\) string(?<hint> \(declare SearchEmbeddingInput with this signature, not the one it has now\))$`
		Lost{},
		Generic[int]{},
	}}
}
