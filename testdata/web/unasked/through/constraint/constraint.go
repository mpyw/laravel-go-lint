// Package constraint gives a form to a function whose constraint has the method, so the method may run.
package constraint

import (
	"go.laravel.com/web"

	"example.com/app/web/unasked/helper"
)

// Read reads one.
func Read(r *web.Request) error {
	form, err := r.Bind[helper.Post]()
	if err != nil {
		return err
	}
	return helper.AskAny(form, r)
}
