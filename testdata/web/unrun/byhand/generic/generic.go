// Package generic validates a form of any type with validation.Validate.
package generic

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// Post has rules.
type Post struct{ Title string }

// Rules asks nothing.
func (*Post) Rules() validation.Rules { return validation.Rules{} }

// Check validates whatever it is given.
func Check[T any](ctx context.Context, form *T) error {
	_, err := validation.Validate(ctx, form)
	return err
}

// Draft reads a form.
func Draft(r *web.Request) error {
	_, err := r.Bind[Post]()
	return err
}
