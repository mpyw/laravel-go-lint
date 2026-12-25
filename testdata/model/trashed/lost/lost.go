// Package lost is an application that filters by deleted_at, shows it, and never sets it.
package lost

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"
	"go.laravel.com/web"

	"example.com/app/model/trashed/handlers"
	"example.com/app/model/trashed/models"
)

// createPosts makes the column, and an index on it.
func createPosts(ctx context.Context) error {
	if err := schema.Create(ctx, "posts", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.Timestamp("deleted_at").Nullable()
		table.Index("deleted_at")
	}); err != nil {
		return err
	}
	_, err := db.Exec(ctx, "create index live on posts (title) where deleted_at is null")

	return err
}

// PostJSON is a post as a client sees it.
func PostJSON(post models.Post) *web.Response {
	return web.JSON(map[string]any{"id": post.ID, "deleted_at": post.DeletedAt})
}

// A Row is a post on a page.
type Row struct{ DeletedAt any }

func RowOf(post models.Post) Row { return Row{DeletedAt: post.DeletedAt} }

func Hidden(column string) bool { return column == "deleted_at" }

func Options() laravel.Options {
	_ = handlers.Destroy

	return laravel.Options{ // want `^model\.Delete at example\.com/app/model/trashed/handlers/handlers\.go:14, example\.com/app/model/trashed/handlers/handlers\.go:18 removes the rows of models\.Post for good, since Laravel Go has no soft deletes, and nothing in the application sets deleted_at$` `^model\.Destroy at example\.com/app/model/trashed/handlers/handlers\.go:22 removes the rows of models\.Comment for good` `^the Delete method of model\.Builder at example\.com/app/model/trashed/handlers/handlers\.go:26 removes the rows of models\.Reply for good` `^model\.Delete at example\.com/app/model/trashed/handlers/handlers\.go:55 removes the rows of models\.Reply for good`
		Migrations: []db.Migration{{Name: "create_posts", Run: createPosts}},
	}
}

// Remove is in the package of the application, so it has the report itself.
func Remove(ctx context.Context, post *models.Post) error {
	return model.Delete(ctx, post) // want `^model\.Delete removes the rows of models\.Post for good, since Laravel Go has no soft deletes, and nothing in the application sets deleted_at$`
}
