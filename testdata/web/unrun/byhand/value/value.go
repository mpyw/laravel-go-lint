// Package value takes validation.Validate as a value.
package value

import (
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// Post has rules.
type Post struct{ Title string }

// Rules asks nothing.
func (*Post) Rules() validation.Rules { return validation.Rules{} }

// Check is validation.Validate.
var Check = validation.Validate[Post]

// Draft reads a form.
func Draft(r *web.Request) error {
	_, err := r.Bind[Post]()
	return err
}
