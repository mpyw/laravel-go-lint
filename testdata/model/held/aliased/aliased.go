// Package aliased updates a time whose type has another name.
package aliased

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Time is a time.
type Time = time.Time

// Post is a model.
type Post struct {
	ID          int64
	PublishedAt *Time
}

// Unpublish writes NULL, as with a *time.Time: two of those are equal only when neither is nil.
func Unpublish(ctx context.Context, post *Post) error {
	post.PublishedAt = nil

	return model.Update(ctx, post, db.Values{"published_at": post.PublishedAt})
}
