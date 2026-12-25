// Package handlers deletes models for the applications beside it. It has no report,
// since it can't know whether another package sets deleted_at.
package handlers

import (
	"context"

	"go.laravel.com/model"

	"example.com/app/model/trashed/models"
)

func Destroy(ctx context.Context, post *models.Post) error {
	return model.Delete(ctx, post)
}

func APIDestroy(ctx context.Context, post *models.Post) error {
	return model.Delete(ctx, post)
}

func Clear(ctx context.Context, ids []int64) (int64, error) {
	return model.Destroy[models.Comment](ctx, ids...)
}

func Empty(ctx context.Context) (int64, error) {
	return model.Query[models.Reply]().WhereGt("id", 0).Delete(ctx)
}

// ForceDelete means it.
func ForceDelete(ctx context.Context, reply *models.Reply) error {
	return model.Delete(ctx, reply)
}

// Sweep reads the column, so it knows what it deletes.
func Sweep(ctx context.Context) (int64, error) {
	return model.Query[models.Reply]().WhereNotNull("deleted_at").Delete(ctx)
}

func Unpublish(ctx context.Context, comment *models.Comment) error {
	if comment.DeletedAt == nil {
		return nil
	}

	return model.Delete(ctx, comment)
}

// PurgeReplies is a job whose name says what it does.
type PurgeReplies struct{}

func (PurgeReplies) Handle(ctx context.Context) error {
	return model.Delete(ctx, &models.Reply{ID: 1})
}

// Remover is a function in a variable, which has no name of its own.
var Remover = func(ctx context.Context, reply *models.Reply) error { return model.Delete(ctx, reply) }

type names []string

func Forget(ctx context.Context, list *names) error { return model.Delete(ctx, list) }

func Untag(ctx context.Context, tag *models.Tag) error { return model.Delete(ctx, tag) }

func Discard(ctx context.Context, draft *models.Draft) error { return model.Delete(ctx, draft) }

func Remove(ctx context.Context, note *models.Note) error { return model.Delete(ctx, note) }

func RemoveAny[T any](ctx context.Context, m *T) error { return model.Delete(ctx, m) }
