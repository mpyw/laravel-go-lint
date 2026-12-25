package filtered

import (
	"go.laravel.com"
	"go.laravel.com/model"
)

// Fields are those of each model here.
type Fields struct {
	ID    int64
	Title string `search:"text"`
}

// These have a SearchIndexed of another struct.
type (
	ByPointer struct{ Fields }
	Twice     struct{ Fields }
	Deeper    struct{ Fields }
)

// PointerQuery embeds a pointer, which is nil when the boot uses it.
type PointerQuery struct{ *model.Builder[ByPointer] }

// Extra is embedded beside a builder.
type Extra struct{}

// TwiceQuery embeds two structs.
type TwiceQuery struct {
	model.Builder[Twice]
	Extra
}

// DeeperQuery embeds a struct that embeds the builder.
type DeeperQuery struct{ Inner }

// Inner embeds the builder.
type Inner struct{ model.Builder[Deeper] }

// SearchIndexed takes a struct that embeds a pointer.
func (ByPointer) SearchIndexed(q *PointerQuery) *PointerQuery { return q }

// SearchIndexed takes a struct with more than the builder.
func (Twice) SearchIndexed(q *TwiceQuery) *TwiceQuery { return q }

// SearchIndexed takes a struct that embeds another.
func (Deeper) SearchIndexed(q *DeeperQuery) *DeeperQuery { return q }

// Unsure is a list whose models have no report, though the boot or a search fails to do
// what they say.
func Unsure() laravel.Options {
	return laravel.Options{Searchable: []any{ByPointer{}, Twice{}, Deeper{}}}
}
