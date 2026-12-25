// Package typed gives a form to a function that validates one of any type.
package typed

import (
	"go.laravel.com/web"

	"example.com/app/web/unasked/helper"
)

// Read reads one.
func Read(r *web.Request) error {
	var post helper.Post
	if err := r.BindInto(&post); err != nil {
		return err
	}

	return check(r, &post)
}

func check[T any](r *web.Request, form *T) error { return r.ValidateInto(form) }
