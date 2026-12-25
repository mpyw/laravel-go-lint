// Package models holds the models that the applications beside it delete.
package models

import (
	"context"
	"time"

	"go.laravel.com/model"
)

type (
	Post struct {
		ID        int64
		Title     string
		DeletedAt *time.Time `json:"deleted_at"`
	}

	Comment struct {
		ID        int64
		DeletedAt *time.Time
	}

	Reply struct {
		ID        int64
		DeletedAt *time.Time
	}

	// Tag has no column for a soft delete.
	Tag struct{ ID int64 }

	// Draft has a hook, which may keep a copy.
	Draft struct {
		ID        int64
		DeletedAt *time.Time
	}

	// Note has the column under another name.
	Note struct {
		ID      int64
		Removed *time.Time `db:"deleted_at"`
	}
)

func (*Draft) Deleting(context.Context) error { return nil }

// Posts are the posts that aren't deleted, as the author thinks.
func Posts() *model.Builder[Post] {
	return model.Query[Post]().WhereNull("deleted_at").OrderBy("posts.deleted_at")
}
