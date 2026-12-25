// Package value takes validation.Validate as a value.
package value

import (
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// post has rules.
type post struct{ Title string }

// Rules asks nothing.
func (*post) Rules() validation.Rules { return validation.Rules{} }

// check is validation.Validate.
var check = validation.Validate[post]

var _ = check

// Draft reads a form.
func Draft(r *web.Request) error {
	_, err := r.Bind[post]()
	return err
}
