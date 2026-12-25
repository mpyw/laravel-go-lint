// Package value takes a method that validates its form as a value.
package value

import (
	"go.laravel.com/web"

	"example.com/app/web/unasked/helper"
)

// Read reads one.
func Read(r *web.Request) error {
	_, err := r.Bind[helper.Post]()

	return err
}

// Check validates one.
func Check(r *web.Request) (helper.Post, error) {
	validate := (*web.Request).Validate[helper.Post]

	return validate(r)
}
