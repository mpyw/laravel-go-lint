// Package reflected reads tags itself, with reflect.
package reflected

import (
	"reflect"

	"go.laravel.com/web"
)

// Form has tags.
type Form struct {
	Email string `validate:"required"`
}

// Read reads a form.
func Read(r *web.Request) (string, error) {
	form, err := r.Validate[Form]()
	return reflect.TypeFor[Form]().Field(0).Tag.Get("validate") + form.Email, err
}
