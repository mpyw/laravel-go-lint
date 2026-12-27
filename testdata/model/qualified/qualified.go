// Package qualified holds the cases of the columns with a table before them
// that OrderBySum and the like are given. The oracle runs each on SQLite.
package qualified

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type (
	User struct {
		ID    int64
		Posts []Post `model:"has_many"`
		Notes []Note `model:"has_many"`
	}
	Post struct {
		ID      int64
		UserID  int64
		Votes   int64
		Options db.JSON[map[string]int]
	}
	// A Note has a table whose name isn't known before it runs.
	Note struct {
		ID     int64
		UserID int64
		Votes  int64
	}
)

var notes = "qualified_notes"

func (User) TableName() string { return "qualified_users" }

func (Post) TableName() string { return "qualified_posts" }

func (Note) TableName() string { return notes }

func get(ctx context.Context, q *model.Builder[User]) error {
	_, err := q.Get(ctx)

	return err
}

// Cases are queries that the database refuses.
var Cases = []func(context.Context) error{
	func(ctx context.Context) error {
		return get(ctx, model.Query[User]().OrderBySumDesc("posts", "qualified_posts.votes")) // want `this query fails when it runs, since "qualified_posts\.votes" has a table before the column: write "votes"$`
	},
	func(ctx context.Context) error {
		return get(ctx, model.Query[User]().OrderBySum("posts", " qualified_posts.votes ")) // want `this query fails when it runs, since " qualified_posts\.votes " has a table before the column: write "votes"$`
	},
	func(ctx context.Context) error {
		return get(ctx, model.Query[User]().OrderByAvg("posts", "qualified_posts.votes").Reorder()) // want `this query fails when it runs, since "qualified_posts\.votes" has a table before the column: write "votes"$`
	},
	func(ctx context.Context) error {
		return get(ctx, model.Query[User]().OrderByMinDesc("posts", "qualified_users.id")) // want `this query fails when it runs, since "qualified_users\.id" has a table before the column$`
	},
	func(ctx context.Context) error {
		return get(ctx, model.Query[User]().OrderByMax("notes", "qualified_notes.votes")) // want `this query fails when it runs, since "qualified_notes\.votes" has a table before the column$`
	},
}

// Clean are queries that the database runs.
var Clean = []func(context.Context) error{
	func(ctx context.Context) error {
		return get(ctx, model.Query[User]().OrderBySumDesc("posts", "votes").OrderByAvg("posts", "votes"))
	},
	func(ctx context.Context) error {
		return get(ctx, model.Query[User]().OrderByMax("notes", "votes").OrderBy("qualified_users.id"))
	},
	func(ctx context.Context) error {
		return get(ctx, model.Query[User]().WhereRelation("posts", "qualified_posts.votes", ">", 1))
	},
}

// Later are queries that the framework refuses for the key of a JSON path,
// in words that the analyzer doesn't know. The oracle checks that they fail.
var Later = []func(context.Context) error{
	func(ctx context.Context) error {
		return get(ctx, model.Query[User]().OrderBySum("posts", "options->votes"))
	},
	func(ctx context.Context) error {
		return get(ctx, model.Query[User]().OrderBySum("posts", "qualified_posts.options->votes"))
	},
}
