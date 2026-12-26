package example1432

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
	Title string `search:"txt"`
}

func _(r *web.Request) {
listed := []any{Post{}}
laravel.New(laravel.Options{
	Searchable: listed,
})
}
