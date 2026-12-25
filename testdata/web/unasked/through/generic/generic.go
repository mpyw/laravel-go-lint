// Package generic takes a method that validates a form of any type as a value.
package generic

import (
	"go.laravel.com/web"

	"example.com/app/web/unasked/helper"
)

// Read reads one.
func Read(r *web.Request) error {
	if _, err := r.Bind[helper.Post](); err != nil {
		return err
	}

	return check[helper.Post](r)
}

func check[T any](r *web.Request) error {
	validate := r.Validate[T]
	_, err := validate()

	return err
}
