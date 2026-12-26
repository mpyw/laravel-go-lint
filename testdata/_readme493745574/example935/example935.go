package example935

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

type Broken struct {
	ID    int64
	Posts []Post `model:"hasmany"`
}

func _() {
model.Query[Broken]().With("posts")
}
