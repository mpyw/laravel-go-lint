package example922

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

type EditPost struct {
	Title string `json:"title"`
}

func Edit(r *web.Request) *web.Response {
	post, err := model.FromRoute[Post](r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[EditPost]()
	if err != nil {
		return web.Fail(err)
	}
	post.Title = form.Title
	err = model.Save(r, &post)
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
