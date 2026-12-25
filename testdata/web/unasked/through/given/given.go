// Package given gives a form to a function that validates any.
package given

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

func check(r *web.Request, form any) error { return r.ValidateInto(form) }
