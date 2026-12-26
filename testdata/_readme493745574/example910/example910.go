package example910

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

type Owner struct {
	ID       int64
	Posts    []Post    `model:"has_many"`
	Comments []Comment `model:"has_many_through,through=posts.comments"`
}
