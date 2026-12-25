// Package gate gives a form to a method of an interface, so the method may run.
package gate

import (
	"go.laravel.com/web"

	"example.com/app/web/unasked/helper"
)

// Read reads one.
func Read(r *web.Request, gate helper.Gate) error {
	form, err := r.Bind[helper.Post]()
	if err != nil {
		return err
	}
	return gate.Ask(r, form)
}
