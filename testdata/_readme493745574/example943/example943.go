package example943

import (
	"time"

	"go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

type Post struct {
	ID        int64      `json:"id"`
	Title     string     `json:"title"`
	DeletedAt *time.Time `json:"-"`
}

var (
	_ = laravel.Options{Logger: nil}
	_ = date.Now
	_ = db.Values{}
	_ = model.Query[Post]
)

func Import(r *web.Request) *web.Response {
	post, err := r.Validate[Post]()
	if err != nil {
		return web.Fail(err)
	}
	post.ID = 0
	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
