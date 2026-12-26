// Package aliasedquery names a query of a model.
package aliasedquery

import (
	"context"

	"go.laravel.com/model"
)

// Post is a model.
type Post struct {
	ID    int64
	Title string
}

// Posts is a query of posts.
type Posts = model.Builder[Post]

func posts() *Posts { return model.Query[Post]() }

// Find finds a post by its title.
func Find(ctx context.Context) (Post, error) {
	return posts().Where("titel", "=", "a").First(ctx) // want `^Post has no column "titel": its columns are id, title(?<hint> \(did you mean "title"\?\))$`
}
