// Package columns holds the cases of the columns that a search filters or sorts by.
// Each of those with a report fails.
package columns

import (
	"context"

	"go.laravel.com/pagination"
	"go.laravel.com/search"

	"example.com/app/search/models"
)

const views = "views"

// A Post is one of another package.
type Post = models.Post

// Searches are the searches of an application that lists the models.
var Searches = []func(ctx context.Context) error{
	func(ctx context.Context) error {
		_, err := search.Query[models.Post]("go").WhereEq("views", 3).Get(ctx) // want "a search of `models.Post` can't filter on `views`, which isn't tagged `search:\"filterable\"`; add `filterable` to the search tag of `models.Post`'s `Views` field"
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[models.Post]("go").WhereNe(views, 3).Keys(ctx) // want "a search of `models.Post` can't filter on `views`, which isn't tagged `search:\"filterable\"`; add `filterable` to the search tag of `models.Post`'s `Views` field"
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[Post]("go").WhereLt("views", 3).First(ctx) // want "a search of `models.Post` can't filter on `views`, which isn't tagged `search:\"filterable\"`; add `filterable` to the search tag of `models.Post`'s `Views` field"
		return err
	},
	func(ctx context.Context) error {
		q := search.Query[models.Post]("go")
		q = q.WhereLe("title", "m") // want "a search of `models.Post` can't filter on `title`, which isn't tagged `search:\"filterable\"`; add `filterable` to the search tag of `models.Post`'s `Title` field"
		_, err := q.Paginate(ctx, pagination.Page{Number: 1, Size: 15})
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[models.Post]("go").
			WhereGt("kind", "a"). // want "a search of `models.Post` can't filter on `kind`, which isn't tagged `search:\"filterable\"`; add `filterable` to the search tag of `models.Post`'s `Category` field"
			SimplePaginate(ctx, pagination.Page{Number: 1, Size: 15})
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[models.Post]("go").WhereGe("address_city", "a").Get(ctx) // want "a search of `models.Post` can't filter on `address_city`, which isn't tagged `search:\"filterable\"`; add `filterable` to the search tag of `models.Post`'s `City` field"
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[models.Post]("go").WhereIn("updated_at", []int{1}).Get(ctx) // want "a search of `models.Post` can't filter on `updated_at`, which isn't tagged `search:\"filterable\"`; add `filterable` to the search tag of `models.Post`'s `UpdatedAt` field"
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[models.Post]("go").WhereNotIn("views", []int{1}).Get(ctx) // want "a search of `models.Post` can't filter on `views`, which isn't tagged `search:\"filterable\"`; add `filterable` to the search tag of `models.Post`'s `Views` field"
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[models.Post]("go").OrderBy("user_id").Get(ctx) // want "a search of `models.Post` can't sort on `user_id`, which isn't tagged `search:\"sortable\"`; add `sortable` to the search tag of `models.Post`'s `UserID` field"
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[models.Post]("go").OrderByDesc("views").Get(ctx) // want "a search of `models.Post` can't sort on `views`, which isn't tagged `search:\"sortable\"`; add `sortable` to the search tag of `models.Post`'s `Views` field"
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[models.Post]("go").Latest("updated_at").Get(ctx) // want "a search of `models.Post` can't sort on `updated_at`, which isn't tagged `search:\"sortable\"`; add `sortable` to the search tag of `models.Post`'s `UpdatedAt` field"
		return err
	},
	func(ctx context.Context) error {
		_, err := (*search.Builder[models.Post]).Oldest(search.Query[models.Post]("go"), "views").Get(ctx) // want "a search of `models.Post` can't sort on `views`, which isn't tagged `search:\"sortable\"`; add `sortable` to the search tag of `models.Post`'s `Views` field"
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[models.Post]("go").WhereEq("slgu", "a").Get(ctx) // want "`models.Post` has no column `slgu`(?<hint> \\(did you mean \"slug\"\\?\\))$"
		return err
	},
	// The builder compares the name as it is.
	func(ctx context.Context) error {
		_, err := search.Query[models.Post]("go").WhereEq("posts.slug", "a").Get(ctx) // want "`models.Post` has no column `posts.slug`$"
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[models.Post]("go").OrderBy("tilte").Get(ctx) // want "`models.Post` has no column `tilte`$"
		return err
	},
	// The key's column has its own name, and created_at isn't there.
	func(ctx context.Context) error {
		_, err := search.Query[models.Ticket]("go").WhereEq("id", 1).Get(ctx) // want "`models.Ticket` has no column `id`$"
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[models.Ticket]("go").OrderBy("coed").Get(ctx) // want "`models.Ticket` has no column `coed`(?<hint> \\(did you mean \"code\"\\?\\))$"
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[models.Ticket]("go").Latest().Get(ctx) // want "`models.Ticket` has no column `created_at`(?<hint> \\(give Latest a column, such as \"code\": without one, it sorts by created_at\\))$"
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[models.Ticket]("go").Oldest().Get(ctx) // want "`models.Ticket` has no column `created_at`(?<hint> \\(give Oldest a column, such as \"code\": without one, it sorts by created_at\\))$"
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[models.Dated]("go").Latest().Get(ctx) // want "`models.Dated` has no column `created_at`(?<hint> \\(give Latest a column, such as \"created\": without one, it sorts by created_at\\))$"
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[models.Dated]("go").Latest("created").Get(ctx)
		return err
	},
	// The fields of a document take the place of the model's.
	func(ctx context.Context) error {
		_, err := search.Query[models.Article]("go").WhereEq("notes", "a").Get(ctx) // want "a search of `models.Article` can't filter on `notes`, which isn't tagged `search:\"filterable\"`; add `filterable` to the search tag of `models.ArticleDocument`'s `Notes` field"
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[models.Article]("go").WhereEq("user_id", 1).Get(ctx) // want "`models.ArticleDocument` has no field for `user_id`; `models.Article`'s SearchDocument returns a `models.ArticleDocument`, whose fields replace the model's in the index, so add the field to `models.ArticleDocument`, tagged `search:\"filterable\"`$"
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[models.Article]("go").OrderBy("word").Get(ctx) // want "`models.ArticleDocument` has no field for `word`; `models.Article`'s SearchDocument returns a `models.ArticleDocument`, whose fields replace the model's in the index, so add the field to `models.ArticleDocument`, tagged `search:\"sortable\"`(?<hint> \\(did you mean \"words\"\\?\\))$"
		return err
	},

	// These are right.
	func(ctx context.Context) error {
		_, err := search.Query[models.Post]("go").
			WhereEq("id", 1).
			WhereEq("user_id", 1).
			WhereIn("slug", []string{"a"}).
			WhereGe("created_at", 0).
			OrderBy("kind").
			OrderByDesc("id").
			Latest().
			Oldest("slug").
			With("user").
			When(true, func(q *search.Builder[models.Post]) *search.Builder[models.Post] { return q.WhereEq("slug", "a") }).
			Get(ctx)
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[models.Ticket]("go").WhereEq("code", "a").OrderBy("code").Get(ctx)
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[models.Ticket]("go").Latest("code").Get(ctx)
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[models.Article]("go").WhereEq("author", "a").WhereEq("id", 1).OrderBy("words").Latest("id").Get(ctx)
		return err
	},
	func(ctx context.Context) error {
		_, err := search.Query[models.Post]("go").WhereEqIf(false, "views", 1).Get(ctx)
		return err
	},
}
