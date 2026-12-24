// Package reindex holds the cases of a SearchNeedsReindex whose parameter is no
// struct. The boot panics on it in words of reflect's, which don't name the method.
package reindex

import (
	"go.laravel.com"
	"go.laravel.com/model"
)

// Fields are those of each model here.
type Fields struct {
	ID    int64
	Title string `search:"text"`
}

// These take something else than the event.
type (
	Pointer struct{ Fields }
	Spread  struct{ Fields }
	Any     struct{ Fields }
	Right   struct{ Fields }
)

// SearchNeedsReindex takes a pointer to the event.
func (Pointer) SearchNeedsReindex(e *model.Updated[Pointer]) bool { return len(e.Changes) > 0 }

// SearchNeedsReindex takes any number of events.
func (Spread) SearchNeedsReindex(events ...model.Updated[Spread]) bool { return len(events) > 0 }

// SearchNeedsReindex takes anything.
func (Any) SearchNeedsReindex(e any) bool { return e != nil }

// SearchNeedsReindex takes the event.
func (Right) SearchNeedsReindex(e model.Updated[Right]) bool { return len(e.Changes) > 0 }

// Lists are the lists of an application.
var Lists = []func() laravel.Options{
	func() laravel.Options {
		return laravel.Options{Searchable: []any{Pointer{}}} // want `laravel.New panics on reindex.Pointer's SearchNeedsReindex, since its parameter isn't a struct: declare it as func \(Pointer\) SearchNeedsReindex\(e model.Updated\[Pointer\]\) bool$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{Spread{}}} // want `laravel.New panics on reindex.Spread's SearchNeedsReindex, since its parameter isn't a struct: declare it as func \(Spread\) SearchNeedsReindex\(e model.Updated\[Spread\]\) bool$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{Any{}}} // want `laravel.New panics on reindex.Any's SearchNeedsReindex, since its parameter isn't a struct: declare it as func \(Any\) SearchNeedsReindex\(e model.Updated\[Any\]\) bool$`
	},
	func() laravel.Options {
		return laravel.Options{Searchable: []any{Right{}}}
	},
}
