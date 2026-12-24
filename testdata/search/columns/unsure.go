package columns

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/search"

	"example.com/app/search/models"
)

// builder has the methods of the framework's.
type builder struct{}

func (builder) WhereEq(string, any) builder { return builder{} }

// Unsure are searches that have no report.
func Unsure(ctx context.Context, column string, columns []string, terms bool) {
	// The column isn't known, or its filter may not be there.
	search.Query[models.Post]("go").WhereEq(column, 1).OrderBy(column).Latest(column).Get(ctx)
	search.Query[models.Post]("go").Latest(columns...).Get(ctx)
	search.Query[models.Post]("go").WhereEqIf(terms, "views", 1).Get(ctx)
	// Latest panics on two columns.
	search.Query[models.Post]("go").Latest("views", "title").Get(ctx)
	// The boot fails on the model's tags, or no search finds it.
	search.Query[models.Draft]("go").WhereEq("views", 1).Get(ctx)
	search.Query[models.Review]("go").WhereEq("views", 1).Get(ctx)
	search.Query[models.Comment]("go").WhereEq("body", 1).Get(ctx)
	search.Query[*models.Post]("go").WhereEq("views", 1).Get(ctx)
	// These are other methods.
	search.Query[models.Post]("views").With("views").Get(ctx)
	builder{}.WhereEq("views", 1)
	model.Query[models.Post]().WhereEq("views", 1).Get(ctx)
	where := search.Query[models.Post]("go").WhereEq
	where("views", 1).Get(ctx)
}

// generic searches a model that isn't known.
func generic[T any](ctx context.Context) ([]T, error) {
	return search.Query[T]("go").WhereEq("views", 1).Get(ctx)
}

var _ = generic[models.Post]
