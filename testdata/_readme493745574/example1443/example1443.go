package example1443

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

func _(r *web.Request) {
search.Query[models.Post](terms).
	WhereEq("user_id", 1).
	Options(map[string]any{"filter": "user_id = 1 OR views > 100"}).
	Get(r)
}
