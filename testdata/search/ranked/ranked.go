// Package ranked holds the cases of the methods that say how a search ranks. Each of
// those with a report fails, for one of the values of on at least.
package ranked

import (
	"context"

	"go.laravel.com/pagination"
	"go.laravel.com/search"

	"example.com/app/search/models"
)

const blank = " \t"

// Post is one of another package.
type Post = models.Post

// Searches are the searches of an application that lists the models.
var Searches = []func(ctx context.Context, on bool) error{
	// An option without the search that it is for.
	func(ctx context.Context, _ bool) error {
		_, err := search.Query[models.Post]("go").MinSimilarity(0.5).Get(ctx) // want "MinSimilarity sets the least similarity of a semantic or hybrid search, but the search of `models.Post` is a text search; call Semantic or Hybrid, or remove MinSimilarity$"
		return err
	},
	func(ctx context.Context, _ bool) error {
		_, err := search.Query[Post]("go").Weights(1, 2).Keys(ctx) // want "Weights weighs a hybrid search's text and semantic rankings, but the search of `models.Post` is a text search; call Hybrid, or remove Weights$"
		return err
	},
	func(ctx context.Context, _ bool) error {
		_, err := search.Query[models.Post]("go").Semantic().Weights(1, 2).First(ctx) // want "Weights weighs a hybrid search's text and semantic rankings, but the search of `models.Post` is a semantic search; call Hybrid in place of Semantic, or remove Weights$"
		return err
	},
	func(ctx context.Context, _ bool) error {
		_, err := search.Query[models.Post]("go").Weights(1, 2).Hybrid().Semantic().Get(ctx) // want "Weights weighs a hybrid search's text and semantic rankings, but the search of `models.Post` is a semantic search; call Hybrid in place of Semantic, or remove Weights$"
		return err
	},
	func(ctx context.Context, on bool) error {
		_, err := search.Query[models.Post]("go").When(on, func(q *search.Builder[models.Post]) *search.Builder[models.Post] {
			return q.Semantic()
		}).MinSimilarity(0.5).Get(ctx) // want "MinSimilarity sets the least similarity of a semantic or hybrid search, but the search of `models.Post` is a text search; call Semantic or Hybrid, or remove MinSimilarity(?<hint> \\(call MinSimilarity where Semantic is called, in the function given to When\\))$"
		return err
	},
	func(ctx context.Context, on bool) error {
		_, err := search.Query[models.Post]("go").Weights(1, 2).When(on, (*search.Builder[models.Post]).Hybrid).Get(ctx) // want "Weights weighs a hybrid search's text and semantic rankings, but the search of `models.Post` is a text search; call Hybrid, or remove Weights(?<hint> \\(call Weights where Hybrid is called, in the function given to When\\))$"
		return err
	},
	func(ctx context.Context, on bool) error {
		_, err := search.Query[models.Post]("go").When(on, (*search.Builder[models.Post]).Semantic).Weights(1, 2).Get(ctx) // want "Weights weighs a hybrid search's text and semantic rankings, but the search of `models.Post` is a semantic search; call Hybrid in place of Semantic, or remove Weights$"
		return err
	},
	// Two methods run it, and it has one report.
	func(ctx context.Context, on bool) error {
		q := search.Query[models.Post]("go").MinSimilarity(0.5) // want "MinSimilarity sets the least similarity of a semantic or hybrid search, but the search of `models.Post` is a text search; call Semantic or Hybrid, or remove MinSimilarity$"
		if on {
			_, err := q.Keys(ctx)
			return err
		}
		_, err := q.Get(ctx)
		return err
	},
	// The function has the option already.
	func(ctx context.Context, on bool) error {
		_, err := search.Query[models.Post]("go").When(on, func(q *search.Builder[models.Post]) *search.Builder[models.Post] {
			return q.Semantic().MinSimilarity(0.7)
		}).MinSimilarity(0.5).Get(ctx) // want "MinSimilarity sets the least similarity of a semantic or hybrid search, but the search of `models.Post` is a text search; call Semantic or Hybrid, or remove MinSimilarity$"
		return err
	},

	// An order in place of the similarity.
	func(ctx context.Context, _ bool) error {
		_, err := search.Query[models.Post]("go").Semantic().Latest().Get(ctx) // want "a semantic search of `models.Post` ranks its matches by similarity, so it can't also order them by `created_at`; remove OrderBy, Latest, or Oldest, or search with text alone"
		return err
	},
	func(ctx context.Context, on bool) error {
		q := search.Query[models.Post]("go").Hybrid()
		_, err := q.When(on, func(q *search.Builder[models.Post]) *search.Builder[models.Post] {
			return q.WhereEq("user_id", 1).OrderBy("slug") // want "a hybrid search of `models.Post` ranks its matches by similarity, so it can't also order them by `slug`; remove OrderBy, Latest, or Oldest, or search with text alone"
		}).OrderByDesc("id").Paginate(ctx, pagination.Page{Number: 1, Size: 15})
		return err
	},
	func(ctx context.Context, on bool) error {
		_, err := search.Query[models.Post]("go").Oldest("slug").When(on, (*search.Builder[models.Post]).Semantic).Raw(ctx) // want "a semantic search of `models.Post` ranks its matches by similarity, so it can't also order them by `slug`; remove OrderBy, Latest, or Oldest, or search with text alone"
		return err
	},
	// The column has no report of its own, but where the order may stay.
	func(ctx context.Context, _ bool) error {
		_, err := search.Query[models.Ticket]("go").Semantic().Latest().OrderBy("title").Get(ctx) // want "a semantic search of `models.Ticket` ranks its matches by similarity, so it can't also order them by `created_at`; remove OrderBy, Latest, or Oldest, or search with text alone$"
		return err
	},
	func(ctx context.Context, on bool) error {
		_, err := search.Query[models.Ticket]("go").When(on, (*search.Builder[models.Ticket]).Semantic).Latest().Get(ctx) // want "a semantic search of `models.Ticket` ranks its matches by similarity, so it can't also order them by `created_at`; remove OrderBy, Latest, or Oldest, or search with text alone$" "`models.Ticket` has no column `created_at`(?<hint> \\(give Latest a column, such as \"code\": without one, it sorts by created_at\\))$"
		return err
	},
	func(ctx context.Context, on bool) error {
		q := search.Query[models.Ticket]("go").Latest() // want "a semantic search of `models.Ticket` ranks its matches by similarity, so it can't also order them by `created_at`; remove OrderBy, Latest, or Oldest, or search with text alone$" "`models.Ticket` has no column `created_at`(?<hint> \\(give Latest a column, such as \"code\": without one, it sorts by created_at\\))$"
		if on {
			_, err := q.Semantic().Get(ctx)
			return err
		}
		_, err := q.Get(ctx)
		return err
	},

	// No terms.
	func(ctx context.Context, _ bool) error {
		_, err := search.Query[models.Post]("").Semantic().Get(ctx) // want "a semantic search of `models.Post` compares the meaning of its terms, so it needs terms; run a text search when the terms are empty$"
		return err
	},
	func(ctx context.Context, on bool) error {
		_, err := search.Query[models.Post](blank).When(on, (*search.Builder[models.Post]).Hybrid).Get(ctx) // want "a hybrid search of `models.Post` compares the meaning of its terms, so it needs terms; run a text search when the terms are empty$"
		return err
	},

	// These are right.
	func(ctx context.Context, _ bool) error {
		_, err := search.Query[models.Post]("go").Semantic().MinSimilarity(0.5).Get(ctx)
		return err
	},
	func(ctx context.Context, _ bool) error {
		_, err := search.Query[models.Post]("go").MinSimilarity(0.5).Semantic().Hybrid().Weights(1, 2).Get(ctx)
		return err
	},
	func(ctx context.Context, on bool) error {
		_, err := search.Query[models.Post]("go").When(on, func(q *search.Builder[models.Post]) *search.Builder[models.Post] {
			return q.Hybrid().MinSimilarity(0.5).Weights(1, 2)
		}).Get(ctx)
		return err
	},
	func(ctx context.Context, on bool) error {
		_, err := search.Query[models.Post]("go").
			When(on, (*search.Builder[models.Post]).Semantic).
			When(!on, func(q *search.Builder[models.Post]) *search.Builder[models.Post] { return q.Latest() }).
			Get(ctx)
		return err
	},
	func(ctx context.Context, on bool) error {
		_, err := search.Query[models.Post]("go").
			When(on, (*search.Builder[models.Post]).Semantic).
			When(!on, (*search.Builder[models.Post]).Hybrid).
			MinSimilarity(0.5).
			Get(ctx)
		return err
	},
	func(ctx context.Context, _ bool) error {
		_, err := search.Query[models.Post](blank).Latest().Get(ctx)
		return err
	},
}
