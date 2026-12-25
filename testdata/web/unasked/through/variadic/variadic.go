// Package variadic gives a form to a function that takes any number of them, so the method may run.
package variadic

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
	return helper.Ask(r, form)
}
