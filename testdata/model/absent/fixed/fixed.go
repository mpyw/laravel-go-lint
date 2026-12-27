// Package fixed has the calls of package absent as the reports say to write them.
package fixed

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"example.com/app/model/absent"
)

func stored(ctx context.Context) *absent.Post {
	post, _ := model.Find[absent.Post](ctx, 1)
	return &post
}

// Cases follow the reports of absent.Cases, in their order.
var Cases = []func(r *web.Request) error{
	func(r *web.Request) error {
		form, err := r.Validate[absent.Changes]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Title})
	},
	func(r *web.Request) error {
		var form absent.Changes
		if err := r.ValidateInto(&form); err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"votes": form.Votes})
	},
	func(r *web.Request) error {
		form, err := r.Bind[absent.Nested]()
		if err != nil {
			return err
		}
		_, err = db.Table("posts").Where("id", "=", 1).Update(r, db.Values{"title": form.Post.Title})
		return err
	},
	func(r *web.Request) error {
		form, err := r.Validate[absent.Nested]()
		if err != nil {
			return err
		}
		return db.Transaction(r, func(ctx context.Context) error {
			_, err := model.Query[absent.Post]().Where("id", "=", 1).Update(ctx, db.Values{"title": form.Author})
			return err
		})
	},
	func(r *web.Request) error {
		form, err := r.Validate[absent.Changes]()
		if err != nil {
			return err
		}
		_, err = db.Table("posts").UpdateFrom(r, "posts as p", paired, db.Values{"title": form.Title})
		return err
	},
	func(r *web.Request) error {
		form, err := r.Validate[absent.Changes]()
		if err != nil {
			return err
		}
		_, err = model.Query[absent.Post]().UpdateFrom(r, "posts as p", paired, db.Values{"title": form.Title})
		return err
	},
	func(r *web.Request) error {
		form, err := r.Validate[absent.Limited]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"title": form.Title})
	},
	func(r *web.Request) error {
		form, err := r.Validate[absent.Limited]()
		if err != nil {
			return err
		}
		return model.Update(r, stored(r), db.Values{"votes": form.Votes})
	},
}

func paired(q *db.Query) *db.Query { return q.WhereColumn("p.id", "=", "posts.id") }
