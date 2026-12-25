// Package validator validates forms with a validation.Validator, which takes any.
package validator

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
func Check(ctx context.Context, form any) error {
	_, err := validation.Validator{}.Validate(ctx, validation.Input{Target: form})
	return err
}

// Draft reads a form.
func Draft(r *web.Request) error {
	_, err := r.Bind[Post]()
	return err
}
