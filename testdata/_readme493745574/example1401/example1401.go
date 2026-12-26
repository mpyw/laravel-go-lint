package example1401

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
	ID    int64
	Title string `search:"text"`
}

func (Post) SearchNeedsReindex(e *model.Updated[Post]) bool {
	_, ok := e.Changed("title")
	return ok
}

func _(r *web.Request) {
laravel.New(laravel.Options{
	Searchable: []any{Post{}},
})
}
