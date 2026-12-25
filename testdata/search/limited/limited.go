// Package limited holds the cases of the limit of a search. One with a report finds the
// same without the limit.
package limited

import (
	"context"

	"go.laravel.com/pagination"
	"go.laravel.com/search"

	"example.com/app/search/models"
)

// Searches give the number of tickets that a page of three has, and whether another page
// follows. The table has five.
var Searches = []func(ctx context.Context) (n int, more bool, err error){
	func(ctx context.Context) (int, bool, error) {
		found, err := search.Query[models.Ticket]("").Limit(2).Paginate(ctx, pagination.Page{Number: 1, Size: 3}) // want `Limit has no effect on this search, since Paginate has a page size of its own, and its pages go on past the limit$`
		if err != nil {
			return 0, false, err
		}
		return len(found.Items()), found.HasMorePages(), nil
	},
	func(ctx context.Context) (int, bool, error) {
		size := 2
		_, q := size, search.Query[models.Ticket]("").Limit(size).OrderBy("code") // want `Limit has no effect on this search, since SimplePaginate has a page size of its own, and its pages go on past the limit$`
		found, err := q.SimplePaginate(ctx, pagination.Page{Number: 1, Size: 3})
		if err != nil {
			return 0, false, err
		}
		return len(found.Items()), found.HasMorePages(), nil
	},

	// These have the limit.
	func(ctx context.Context) (int, bool, error) {
		found, err := search.Query[models.Ticket]("").Limit(2).Get(ctx)
		return len(found), false, err
	},
	func(ctx context.Context) (int, bool, error) {
		q := search.Query[models.Ticket]("").Limit(2)
		if _, err := q.Paginate(ctx, pagination.Page{Number: 1, Size: 3}); err != nil {
			return 0, false, err
		}
		found, err := q.Keys(ctx)
		return len(found), false, err
	},
}
