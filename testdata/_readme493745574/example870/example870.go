package example870

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

var (
	ctx       context.Context
	u         User
	p         Post
	c         Comment
	a         Address
	admin     Role
	name      string
	comments  func(*model.Builder[Comment]) *model.Builder[Comment]
	users     *factory.Factory[User]
	posts     *factory.Factory[Post]
	userRoles *factory.Factory[UserRole]
	_         = db.Values{}
	_         = []any{ctx, u, p, c, a, admin, name, comments, users, posts, userRoles}
)

type Writer struct {
	ID         int64
	Posts      []Post `model:"has_many,foreign_key=user_id"`
	PostsVotes *int64 `model:"sum=posts.votes"`
}

func _() {
model.Query[Writer]().
	WithSum("posts", "votes")
}
