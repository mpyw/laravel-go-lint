package tags

import (
	"context"

	"go.laravel.com"
)

// These models have a mistake that isn't reported, or that another analyzer reports.
type (
	// The tag of a field that is no column does nothing.
	hidden struct {
		ID     int64
		Title  string `search:"txt"`
		secret string `search:"text"`
	}
	related struct {
		ID       int64
		Title    string `search:"text"`
		ParentID int64
		Parent   *hidden `model:"belongs_to" search:"filterable"`
	}
	skipped struct {
		ID    int64
		Title string `db:"-" search:"text"`
	}
	// The tag of a model with a document does nothing either.
	documented struct {
		ID    int64
		Title string `search:"text"`
	}
	document struct {
		Body string `search:"filterable"`
	}
	// The framework panics on the tag of an embed, or on the model.
	embedding struct {
		ID    int64
		Title string `db:",embed" search:"txt"`
	}
	embedded struct {
		ID int64
	}
	spanning struct {
		Body string `db:",embed"`
	}
	keyless struct {
		Title string `search:"txt"`
	}
	joined struct {
		Base
		Join struct{ Role string } `model:"join"`
	}
	box[T any] struct {
		ID    int64
		Value T `search:"txt"`
	}
	// The name of a struct in another type's name isn't known.
	unspelled struct {
		ID    int64
		Title string               `search:"text"`
		Extra box[struct{ X int }] `search:"filterable"`
	}
	// An index that reflect doesn't walk twice.
	looped struct {
		ID int64
	}
	loop struct {
		*loop
		Title string `search:"text"`
	}
)

// SearchDocument gives what the index holds.
func (documented) SearchDocument(context.Context) (document, error) { return document{}, nil }

// SearchDocument gives a struct whose tag the framework panics on.
func (embedded) SearchDocument(context.Context) (spanning, error) { return spanning{}, nil }

// SearchDocument gives a struct that embeds a pointer to itself.
func (looped) SearchDocument(context.Context) (loop, error) { return loop{}, nil }

// Options has the name of the framework's.
type Options struct{ Searchable []any }

type misspelled struct {
	ID    int64
	Title string `search:"txt"`
}

// Unsure lists models that have no report.
func Unsure(more []any, model any) []laravel.Options {
	_ = hidden{}.secret
	_ = Options{Searchable: []any{misspelled{}}}
	_ = laravel.Options{Jobs: []any{misspelled{}}}
	listed := []any{misspelled{}}

	return []laravel.Options{
		{Searchable: []any{related{}, skipped{}, documented{}, embedding{}, embedded{}, keyless{}, joined{}, box[int]{}, unspelled{}, looped{}}},
		{Searchable: []any{model, any(misspelled{})}},
		{Searchable: more},
		{Searchable: listed},
		{Searchable: append(more, misspelled{})},
	}
}

// inGeneric lists a type whose name holds what T stands for.
func inGeneric[T any](value T) laravel.Options {
	type row struct {
		ID    int64
		Title string `search:"txt"`
	}

	return laravel.Options{Searchable: []any{row{}, value}}
}

var _ = inGeneric[int]

// Partly has one report: the tag that does nothing has none.
func Partly() laravel.Options {
	return laravel.Options{Searchable: []any{
		hidden{}, // want `tags.hidden.Title has the search tag option "txt", which isn't one of text, prefix, fulltext, weight=N with N at least 1, filterable, and sortable(?<hint> \(did you mean "text"\?\))$`
		// A model has its reports once.
		hidden{},
	}}
}
