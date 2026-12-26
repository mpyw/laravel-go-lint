// Package elsewhere holds functions that loops of package paged call, and whose bodies
// that package can't see.
package elsewhere

import (
	"context"

	"go.laravel.com/db"
)

// Shared is a context that Restore uses.
var Shared context.Context

// Restore adds a post, and gives its ID.
func Restore(id int64) int64 {
	if err := Reinsert(Shared, id); err != nil {
		panic(err)
	}

	return id
}

// Reset puts a post back.
func Reset(ctx context.Context, id int64) error {
	_, err := db.Table("paged_posts").WhereEq("id", id).Update(ctx, db.Values{"status": "pending"})

	return err
}

// Reinsert adds a post.
func Reinsert(ctx context.Context, id int64) error {
	return db.Table("paged_posts").Insert(ctx, db.Values{"id": id, "status": "pending", "notified": false, "votes": 1})
}

// A Store adds posts.
type Store interface {
	Put(ctx context.Context, id int64) error
}

// Posts is the Store of the posts.
type Posts struct{}

// Put adds a post.
func (Posts) Put(ctx context.Context, id int64) error { return Reinsert(ctx, id) }

// A Writer keeps its context.
type Writer struct{ Ctx context.Context }

// Reset puts a post back, and counts it.
func (w Writer) Reset(id int64) int64 {
	n, err := db.Table("paged_posts").WhereEq("id", id).Update(w.Ctx, db.Values{"status": "pending"})
	if err != nil {
		return 0
	}

	return n
}

// Undone yields once, and then puts the post back.
func Undone(ctx context.Context, id int64) func(func() bool) {
	return func(yield func() bool) {
		yield()
		_ = Reinsert(ctx, id)
	}
}
