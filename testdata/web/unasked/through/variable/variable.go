// Package variable keeps a form as what has the method, so the method may run.
package variable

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
	var asker helper.Asker = form

	return next(r, asker)
}

func next(*web.Request, any) error { return nil }
