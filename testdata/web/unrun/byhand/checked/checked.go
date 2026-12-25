// Package checked validates a form with validation.Validate.
package checked

import (
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// post has rules.
type post struct{ Title string }

// Rules asks nothing.
func (*post) Rules() validation.Rules { return validation.Rules{} }

// Store reads the form and validates it by hand.
func Store(r *web.Request) error {
	var form post
	if err := r.BindInto(&form); err != nil {
		return err
	}
	_, err := validation.Validate(r, &form)
	return err
}

// Draft reads it without rules.
func Draft(r *web.Request) error {
	_, err := r.Bind[post]()
	return err
}
