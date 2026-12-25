// Package spread gives validation.Validate its arguments in one call.
package spread

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// post has rules.
type post struct{ Title string }

// Rules asks nothing.
func (*post) Rules() validation.Rules { return validation.Rules{} }

type other struct{ Title string }

func arguments() (context.Context, *other) { return context.Background(), &other{} }

// Check validates what a call gives.
func Check() error {
	_, err := validation.Validate(arguments())
	return err
}

// Draft reads a form.
func Draft(r *web.Request) error {
	_, err := r.Bind[post]()
	return err
}
