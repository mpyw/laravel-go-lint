// Package filtered holds the cases of a SearchIndexed that a search doesn't call.
package filtered

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/model"
	"go.laravel.com/search"
)

// A Hidden has a SearchIndexed of a builder of its own.
type Hidden struct {
	ID     int64
	Title  string `search:"text"`
	Public bool
}

// A Query has the methods of a builder.
type Query struct{ model.Builder[Hidden] }

// SearchIndexed keeps those that are public.
func (Hidden) SearchIndexed(q *Query) *Query {
	return &Query{*q.WhereEq("public", true)}
}

// A Shown has the SearchIndexed of the report on a Hidden.
type Shown struct {
	ID     int64
	Title  string `search:"text"`
	Public bool
}

// SearchIndexed keeps those that are public.
func (Shown) SearchIndexed(q *model.Builder[Shown]) *model.Builder[Shown] {
	return q.WhereEq("public", true)
}

// A Case is a list and a search of its model, which gives the number of rows that it finds.
type Case struct {
	List   func() laravel.Options
	Search func(ctx context.Context) (int, error)
}

// Cases are those of a table with one public row and one other.
var Cases = []Case{
	{
		func() laravel.Options {
			return laravel.Options{Searchable: []any{Hidden{}}} // want `a search on the database engine finds the rows that filtered.Hidden's SearchIndexed leaves out, since the method takes a \*filtered.Query: declare it as func \(Hidden\) SearchIndexed\(q \*model.Builder\[Hidden\]\) \*model.Builder\[Hidden\]$`
		},
		func(ctx context.Context) (int, error) {
			found, err := search.Query[Hidden]("a").Get(ctx)
			return len(found), err
		},
	},
	{
		func() laravel.Options { return laravel.Options{Searchable: []any{Shown{}}} },
		func(ctx context.Context) (int, error) {
			found, err := search.Query[Shown]("a").Get(ctx)
			return len(found), err
		},
	},
}
