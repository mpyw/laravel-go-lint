// Package held keeps forms in an interface with a Rules method.
package held

import (
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

// Post has rules.
type Post struct{ Title string }

// Rules asks nothing.
func (*Post) Rules() validation.Rules { return validation.Rules{} }

// Form is any form with rules.
type Form interface{ Rules() validation.Rules }

// Forms are read and validated later.
var Forms []Form

// Draft reads a form.
func Draft(r *web.Request) error {
	_, err := r.Bind[Post]()
	return err
}
