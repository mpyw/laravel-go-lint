package example1426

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

type PostSearch struct {
	Q string `json:"q"`
}

func _(r *web.Request) {
params, err := r.Query[PostSearch]()
if err != nil {
	return
}
search.Query[models.Post](params.Q).
	When(params.Q != "", func(
		q *search.Builder[models.Post],
	) *search.Builder[models.Post] {
		return q.Semantic().MinSimilarity(0.5)
	}).
	Get(r)
}
