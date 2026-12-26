package example940

import (
	"time"

	"go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/validation"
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

var _ validation.Rules

type Edits struct {
	Title validation.Sometimes[string] `json:"title"`
}

func retitle(r *web.Request, post *Post) error {
	form, err := r.Validate[Edits]()
	if err != nil || !form.Title.Present {
		return err
	}

	return model.Update(r, post, db.Values{"title": form.Title.Value})
}
