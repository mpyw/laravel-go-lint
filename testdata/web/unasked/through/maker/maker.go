// Package maker gives a form to a function that it gets from another, so the method may run.
package maker

import (
	"go.laravel.com/web"

	"example.com/app/web/unasked/helper"
)

// Read reads one.
func Read(r *web.Request) error {
	form, err := r.Bind[helper.Post]()
	if err != nil {
		return err
	}
	return helper.Maker()(r, form)
}
