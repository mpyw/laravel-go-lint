// Package elsewhere holds functions that loops of package paged call, and whose bodies
// that package can't see.
package elsewhere

import (
	"context"

	"go.laravel.com/db"
)

// Label gives a text for a status.
func Label(status string) string { return "post " + status }

// Join gives the first of the texts.
func Join(texts []string) string { return texts[0] }

// Votes reads votes.
func Votes(votes *int64) int64 { return *votes }

// A Tag may have a tag above it.
type Tag struct {
	Name   string
	Parent *Tag
}

// Text gives the name of a tag.
func (t Tag) Text() string { return t.Name }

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
