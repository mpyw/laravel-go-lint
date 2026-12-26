package example1418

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

type Article struct {
	ID     int64
	UserID int64
	Title  string
}

type ArticleDocument struct {
	Title  string `search:"text"`
	UserID int64  `search:"filterable"`
}

func (a Article) SearchDocument(
	context.Context,
) (ArticleDocument, error) {
	return ArticleDocument{
		Title:  a.Title,
		UserID: a.UserID,
	}, nil
}

func _(r *web.Request) {
search.Query[Article](terms).
	WhereEq("user_id", 1).
	Get(r)
}
