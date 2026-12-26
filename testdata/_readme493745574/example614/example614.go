package example614

import (
	"context"
	"database/sql/driver"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

type Book struct {
	ID       int64
	AuthorID int64
}

type Author struct {
	ID    int64
	Books []Book `model:"has_many"`
	Tags  []Tag  `model:"belongs_to_many"`
}

type Tag struct{ ID int64 }

var (
	ctx       context.Context
	u         User
	users     *factory.Factory[User]
	posts     *factory.Factory[Post]
	comments  *factory.Factory[Comment]
	userRoles *factory.Factory[UserRole]
	authors   *factory.Factory[Author]
	books     *factory.Factory[Book]
	fake      *factory.Faker
	_         = time.Hour
	_         driver.Valuer
	_         model.Model
	_         = db.Values{}
	_         = []any{ctx, u, users, posts, comments, userRoles, authors, books}
)

func _() {
authors.AfterCreating(func(
	ctx context.Context, a *Author,
) error {
	_, err := model.Query[Book]().
		WhereEq("id", 1).
		Update(ctx, db.Values{"author_id": a.ID})

	return err
}).Create(ctx)
}
