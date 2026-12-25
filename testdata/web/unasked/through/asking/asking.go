// Package asking gives a form to a function value, so the method may run.
package asking

import (
	"go.laravel.com/web"

	"example.com/app/web/unasked/helper"
)

// Read reads one.
func Read(r *web.Request, ask helper.Asking) error {
	form, err := r.Bind[helper.Post]()
	if err != nil {
		return err
	}
	return ask(r, form)
}
