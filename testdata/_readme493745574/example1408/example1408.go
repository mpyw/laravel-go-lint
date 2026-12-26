package example1408

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/search"
	"go.laravel.com/web"

	"example.com/app/search/models"
)

var (
	terms  string
	column string
	_      context.Context
	_      laravel.Options
	_      *db.Query
	_      model.Change
	_      = search.Query[models.Post]
	_      *web.Request
)

type Post struct {
	ID        int64
	Title     string `search:"text"`
	Published bool
}

func (Post) SearchIndexed(
	q *model.Builder[Post],
) *model.Builder[Post] {
	return q.WhereEq("published", true)
}

func _(r *web.Request) {
laravel.New(laravel.Options{
	Searchable: []any{Post{}},
})
}
