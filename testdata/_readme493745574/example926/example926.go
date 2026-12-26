package main // example926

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

func main() {}

func Destroy(r *web.Request) *web.Response {
	post, err := Live().FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	err = model.Update(r, &post, db.Values{
		"deleted_at": date.Now(r),
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func Live() *model.Builder[Post] {
	return model.Query[Post]().
		WhereNull("deleted_at")
}
