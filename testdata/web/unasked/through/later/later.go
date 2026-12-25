// Package later takes a method that validates a form as a value, which may then
// run for any form.
package later

import (
	"go.laravel.com/web"

	"example.com/app/web/unasked/helper"
)

// Read reads one.
func Read(r *web.Request) error {
	_, err := r.Bind[helper.Post]()

	return err
}

// Check validates a form of a later call.
func Check(r *web.Request, form any) error {
	validate := r.ValidateInto

	return validate(form)
}
